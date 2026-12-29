package shape

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-verification/verify"
)

const blockingServerDetailSuffix = "the server cannot answer while this call blocks; use spawn or execFile and wait for the child to end"

type blockingServerFinding struct {
	File       string `json:"file"`
	ServerLine int    `json:"serverLine"`
	CallLine   int    `json:"callLine"`
}

func blockingServerItems(ctx context.Context, node, root string, env, files []string) ([]verify.StepItem, error) {
	if node == "" || len(files) == 0 {
		return nil, nil
	}
	in, err := json.Marshal(map[string]any{"files": files})
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, node, "-e", blockingServerScript)
	cmd.Dir = root
	cmd.Env = slices.Clone(env)
	cmd.Stdin = bytes.NewReader(in)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("blocking server check: %w: %s", err, strings.TrimSpace(errb.String()))
	}
	var findings []blockingServerFinding
	for _, line := range strings.Split(out.String(), "\n") {
		if rest, ok := strings.CutPrefix(line, "KOGEN_BLOCKING_SERVER:"); ok {
			if err := json.Unmarshal([]byte(rest), &findings); err != nil {
				return nil, fmt.Errorf("blocking server check result: %w", err)
			}
			break
		}
	}
	items := make([]verify.StepItem, 0, len(findings))
	for _, f := range findings {
		items = append(items, verify.StepItem{
			Check:  "blocking_server",
			File:   f.File,
			Target: fmt.Sprintf("%s:%d", f.File, f.CallLine),
			Detail: fmt.Sprintf("line %d blocks server opened at line %d: %s", f.CallLine, f.ServerLine, blockingServerDetailSuffix),
		})
	}
	return items, nil
}

const blockingServerScript = `
const fs = require('fs');
const path = require('path');
const vm = require('vm');

const BLOCKING_NAMES = new Set(['spawnSync', 'execFileSync', 'execSync']);
const KEYWORDS = new Set([
  'async', 'await', 'break', 'case', 'catch', 'class', 'const', 'continue',
  'debugger', 'default', 'delete', 'do', 'else', 'export', 'extends', 'false',
  'finally', 'for', 'function', 'if', 'import', 'in', 'instanceof', 'let',
  'new', 'null', 'of', 'return', 'static', 'super', 'switch', 'this', 'throw',
  'true', 'try', 'typeof', 'var', 'void', 'while', 'with', 'yield'
]);
const REGEX_PREFIX = new Set([
  '(', '[', '{', ',', ';', ':', '=', '+=', '-=', '*=', '/=', '%=', '==', '===',
  '!=', '!==', '<', '>', '<=', '>=', '&&', '||', '??', '!', '~', '?', '+', '-',
  '*', '/', '%', '&', '|', '^', '=>', '...', 'return', 'throw', 'case', 'in',
  'of', 'typeof', 'void', 'delete', 'new', 'await', 'yield', 'else', 'do'
]);

function isIdentStart(ch) {
  return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch === '_' || ch === '$';
}
function isIdentPart(ch) {
  return isIdentStart(ch) || (ch >= '0' && ch <= '9');
}
function isDigit(ch) {
  return ch >= '0' && ch <= '9';
}

function tokenize(src) {
  const tokens = [];
  let i = 0;
  let line = 1;
  const n = src.length;
  const templateBraceStack = [];

  function lastValue() {
    if (tokens.length === 0) return ';';
    return tokens[tokens.length - 1].value;
  }

  function readTemplateChunk() {
    while (i < n) {
      const ch = src[i];
      if (ch === '\\') {
        if (i + 1 < n && src[i + 1] === '\n') line++;
        i += 2;
        continue;
      }
      if (ch === '` + "`" + `') {
        tokens.push({ type: 'str', value: '', line });
        i++;
        return;
      }
      if (ch === '$' && i + 1 < n && src[i + 1] === '{') {
        tokens.push({ type: 'tpl_expr_start', value: '${', line });
        i += 2;
        templateBraceStack.push(0);
        return;
      }
      if (ch === '\n') line++;
      i++;
    }
  }

  while (i < n) {
    const ch = src[i];
    if (ch === ' ' || ch === '\t' || ch === '\r' || ch === '\f' || ch === '\v') {
      i++;
      continue;
    }
    if (ch === '\n') {
      line++;
      i++;
      continue;
    }
    if (ch === '/' && i + 1 < n && src[i + 1] === '/') {
      i += 2;
      while (i < n && src[i] !== '\n') i++;
      continue;
    }
    if (ch === '/' && i + 1 < n && src[i + 1] === '*') {
      i += 2;
      while (i < n && !(src[i] === '*' && i + 1 < n && src[i + 1] === '/')) {
        if (src[i] === '\n') line++;
        i++;
      }
      i += 2;
      continue;
    }
    if (ch === "'" || ch === '"') {
      const startLine = line;
      const quote = ch;
      i++;
      while (i < n && src[i] !== quote) {
        if (src[i] === '\\') {
          if (i + 1 < n && src[i + 1] === '\n') line++;
          i += 2;
          continue;
        }
        if (src[i] === '\n') line++;
        i++;
      }
      i++;
      tokens.push({ type: 'str', value: '', line: startLine });
      continue;
    }
    if (ch === '` + "`" + `') {
      i++;
      readTemplateChunk();
      continue;
    }
    if (ch === '/' && REGEX_PREFIX.has(lastValue())) {
      const startLine = line;
      i++;
      let inClass = false;
      while (i < n) {
        const rc = src[i];
        if (rc === '\\') {
          i += 2;
          continue;
        }
        if (rc === '[') {
          inClass = true;
          i++;
          continue;
        }
        if (rc === ']') {
          inClass = false;
          i++;
          continue;
        }
        if (rc === '/' && !inClass) {
          i++;
          while (i < n && isIdentPart(src[i])) i++;
          break;
        }
        if (rc === '\n') break;
        i++;
      }
      tokens.push({ type: 'regex', value: '', line: startLine });
      continue;
    }
    if (isIdentStart(ch)) {
      const start = i;
      const startLine = line;
      i++;
      while (i < n && isIdentPart(src[i])) i++;
      const word = src.slice(start, i);
      tokens.push({ type: KEYWORDS.has(word) ? 'kw' : 'id', value: word, line: startLine });
      continue;
    }
    if (isDigit(ch)) {
      const start = i;
      const startLine = line;
      i++;
      while (i < n && (isIdentPart(src[i]) || src[i] === '.')) i++;
      tokens.push({ type: 'num', value: src.slice(start, i), line: startLine });
      continue;
    }
    const startLine = line;
    const three = src.slice(i, i + 3);
    if (three === '===' || three === '!==' || three === '...' || three === '>>>') {
      tokens.push({ type: 'punc', value: three, line: startLine });
      i += 3;
      continue;
    }
    const two = src.slice(i, i + 2);
    if (['=>', '?.', '==', '!=', '<=', '>=', '&&', '||', '??', '++', '--', '+=', '-=', '*=', '/=', '%=', '<<', '>>', '**'].includes(two)) {
      tokens.push({ type: 'punc', value: two, line: startLine });
      i += 2;
      continue;
    }
    if (ch === '{' && templateBraceStack.length > 0) {
      templateBraceStack[templateBraceStack.length - 1]++;
      tokens.push({ type: 'punc', value: ch, line: startLine });
      i++;
      continue;
    }
    if (ch === '}' && templateBraceStack.length > 0) {
      if (templateBraceStack[templateBraceStack.length - 1] === 0) {
        templateBraceStack.pop();
        tokens.push({ type: 'tpl_expr_end', value: '}', line: startLine });
        i++;
        readTemplateChunk();
        continue;
      }
      templateBraceStack[templateBraceStack.length - 1]--;
    }
    tokens.push({ type: 'punc', value: ch, line: startLine });
    i++;
  }
  return tokens;
}

function findMatching(tokens, start, openVal, closeVal) {
  let depth = 0;
  for (let i = start; i < tokens.length; i++) {
    const t = tokens[i];
    if (t.value === openVal || (openVal === '{' && t.type === 'tpl_expr_start')) depth++;
    else if (t.value === closeVal || (closeVal === '}' && t.type === 'tpl_expr_end')) {
      depth--;
      if (depth === 0) return i;
    }
  }
  return -1;
}

function splitTopLevel(tokens, start, end, sep) {
  const parts = [];
  let p = 0, b = 0, c = 0;
  let cur = start;
  for (let i = start; i < end; i++) {
    const t = tokens[i];
    if (t.value === '(') p++;
    else if (t.value === ')') p--;
    else if (t.value === '[') b++;
    else if (t.value === ']') b--;
    else if (t.value === '{' || t.type === 'tpl_expr_start') c++;
    else if (t.value === '}' || t.type === 'tpl_expr_end') c--;
    else if (p === 0 && b === 0 && c === 0 && t.value === sep) {
      parts.push([cur, i]);
      cur = i + 1;
    }
  }
  if (cur < end) parts.push([cur, end]);
  return parts;
}

function parseParamNames(tokens, openParen, closeParen) {
  const params = [];
  const parts = splitTopLevel(tokens, openParen + 1, closeParen, ',');
  for (const [s, e] of parts) {
    if (s >= e) continue;
    let idx = s;
    if (tokens[idx].value === '...') idx++;
    if (idx < e && tokens[idx].type === 'id') {
      params.push({ names: [tokens[idx].value] });
    } else if (idx < e && tokens[idx].value === '{') {
      const endBrace = findMatching(tokens, idx, '{', '}');
      const names = [];
      if (endBrace !== -1) {
        for (const [ps, pe] of splitTopLevel(tokens, idx + 1, endBrace, ',')) {
          let colon = -1;
          let depth = 0;
          for (let k = ps; k < pe; k++) {
            const tv = tokens[k].value;
            if (tv === '(' || tv === '[' || tv === '{') depth++;
            else if (tv === ')' || tv === ']' || tv === '}') depth--;
            else if (depth === 0 && tv === ':') { colon = k; break; }
          }
          const nameTok = colon !== -1 ? tokens[colon + 1] : tokens[ps];
          if (nameTok && nameTok.type === 'id') names.push(nameTok.value);
        }
      }
      params.push({ names });
    } else {
      params.push({ names: [] });
    }
  }
  return params;
}

function extractBindingNames(tokens, start, end) {
  const names = [];
  if (start >= end) return names;
  const first = tokens[start];
  if (first.type === 'id') {
    if (start + 2 < end && tokens[start + 1].value === '.' && tokens[start + 2].type === 'id') {
      return [first.value + '.' + tokens[start + 2].value];
    }
    return [first.value];
  }
  if (first.value === 'this' && start + 2 < end && tokens[start + 1].value === '.' && tokens[start + 2].type === 'id') {
    return ['this.' + tokens[start + 2].value];
  }
  if (first.value === '{') {
    const close = findMatching(tokens, start, '{', '}');
    if (close === -1) return names;
    for (const [ps, pe] of splitTopLevel(tokens, start + 1, close, ',')) {
      if (ps >= pe) continue;
      let idx = ps;
      if (tokens[idx].value === '...') idx++;
      let colon = -1;
      let depth = 0;
      for (let k = idx; k < pe; k++) {
        const tv = tokens[k].value;
        if (tv === '(' || tv === '[' || tv === '{') depth++;
        else if (tv === ')' || tv === ']' || tv === '}') depth--;
        else if (depth === 0 && tv === ':') { colon = k; break; }
      }
      const nameIdx = colon !== -1 ? colon + 1 : idx;
      if (nameIdx < pe && tokens[nameIdx].type === 'id') {
        names.push(tokens[nameIdx].value);
      }
    }
    return names;
  }
  if (first.value === '[') {
    const close = findMatching(tokens, start, '[', ']');
    if (close === -1) return names;
    for (const [ps, pe] of splitTopLevel(tokens, start + 1, close, ',')) {
      if (ps >= pe) continue;
      let idx = ps;
      if (tokens[idx].value === '...') idx++;
      if (idx < pe && tokens[idx].type === 'id') {
        names.push(tokens[idx].value);
      }
    }
    return names;
  }
  return names;
}

function collectFunctions(tokens) {
  const funcs = new Map();

  function addFunc(name, params, bodyStart, bodyEnd, isExprBody) {
    if (!name || funcs.has(name)) return;
    funcs.set(name, { name, params, bodyStart, bodyEnd, isExprBody });
  }

  function scanRange(start, end, isTopLevel) {
    for (let i = start; i < end; i++) {
      const t = tokens[i];
      if (t.value === 'function') {
        let j = i + 1;
        let name = null;
        if (j < end && tokens[j].type === 'id') {
          name = tokens[j].value;
          j++;
        }
        if (j < end && tokens[j].value === '(') {
          const closeP = findMatching(tokens, j, '(', ')');
          if (closeP !== -1 && closeP + 1 < end && tokens[closeP + 1].value === '{') {
            const closeB = findMatching(tokens, closeP + 1, '{', '}');
            if (closeB !== -1) {
              if (name && isTopLevel) {
                addFunc(name, parseParamNames(tokens, j, closeP), closeP + 2, closeB, false);
              }
              i = closeB;
              continue;
            }
          }
        }
      }
      if (!isTopLevel) continue;
      let name = null;
      let eqIdx = -1;
      if ((t.value === 'const' || t.value === 'let' || t.value === 'var') && i + 2 < end && tokens[i + 1].type === 'id' && tokens[i + 2].value === '=') {
        name = tokens[i + 1].value;
        eqIdx = i + 2;
      } else if (t.type === 'id' && t.value === 'exports' && i + 3 < end && tokens[i + 1].value === '.' && tokens[i + 2].type === 'id' && tokens[i + 3].value === '=') {
        name = tokens[i + 2].value;
        eqIdx = i + 3;
      } else if (t.type === 'id' && t.value === 'module' && i + 5 < end && tokens[i + 1].value === '.' && tokens[i + 2].value === 'exports' && tokens[i + 3].value === '.' && tokens[i + 4].type === 'id' && tokens[i + 5].value === '=') {
        name = tokens[i + 4].value;
        eqIdx = i + 5;
      } else if (t.type === 'id' && t.value === 'module' && i + 4 < end && tokens[i + 1].value === '.' && tokens[i + 2].value === 'exports' && tokens[i + 3].value === '=' && tokens[i + 4].value === '{') {
        const closeObj = findMatching(tokens, i + 4, '{', '}');
        if (closeObj !== -1) {
          for (const [ps, pe] of splitTopLevel(tokens, i + 5, closeObj, ',')) {
            if (ps + 2 < pe && tokens[ps].type === 'id' && tokens[ps + 1].value === ':') {
              const propName = tokens[ps].value;
              const fn = parseFuncValue(tokens, ps + 2, pe);
              if (fn) addFunc(propName, fn.params, fn.bodyStart, fn.bodyEnd, fn.isExprBody);
            }
          }
          i = closeObj;
          continue;
        }
      }
      if (name && eqIdx !== -1) {
        const fn = parseFuncValue(tokens, eqIdx + 1, end);
        if (fn) {
          addFunc(name, fn.params, fn.bodyStart, fn.bodyEnd, fn.isExprBody);
          i = fn.endIdx;
          continue;
        }
      }
    }
  }

  scanRange(0, tokens.length, true);
  return funcs;
}

function parseFuncValue(tokens, start, limit) {
  let j = start;
  if (j < limit && tokens[j].value === 'async') j++;
  if (j >= limit) return null;
  if (tokens[j].value === 'function') {
    j++;
    if (j < limit && tokens[j].type === 'id') j++;
    if (j < limit && tokens[j].value === '(') {
      const closeP = findMatching(tokens, j, '(', ')');
      if (closeP !== -1 && closeP + 1 < limit && tokens[closeP + 1].value === '{') {
        const closeB = findMatching(tokens, closeP + 1, '{', '}');
        if (closeB !== -1) {
          return { params: parseParamNames(tokens, j, closeP), bodyStart: closeP + 2, bodyEnd: closeB, isExprBody: false, endIdx: closeB };
        }
      }
    }
    return null;
  }
  if (tokens[j].type === 'id' && j + 1 < limit && tokens[j + 1].value === '=>') {
    const params = [{ names: [tokens[j].value] }];
    const bodyTokIdx = j + 2;
    if (bodyTokIdx < limit && tokens[bodyTokIdx].value === '{') {
      const closeB = findMatching(tokens, bodyTokIdx, '{', '}');
      if (closeB !== -1) {
        return { params, bodyStart: bodyTokIdx + 1, bodyEnd: closeB, isExprBody: false, endIdx: closeB };
      }
    }
    const exprEnd = findExprEnd(tokens, bodyTokIdx, limit);
    return { params, bodyStart: bodyTokIdx, bodyEnd: exprEnd, isExprBody: true, endIdx: exprEnd };
  }
  if (tokens[j].value === '(') {
    const closeP = findMatching(tokens, j, '(', ')');
    if (closeP !== -1 && closeP + 1 < limit && tokens[closeP + 1].value === '=>') {
      const params = parseParamNames(tokens, j, closeP);
      const bodyTokIdx = closeP + 2;
      if (bodyTokIdx < limit && tokens[bodyTokIdx].value === '{') {
        const closeB = findMatching(tokens, bodyTokIdx, '{', '}');
        if (closeB !== -1) {
          return { params, bodyStart: bodyTokIdx + 1, bodyEnd: closeB, isExprBody: false, endIdx: closeB };
        }
      }
      const exprEnd = findExprEnd(tokens, bodyTokIdx, limit);
      return { params, bodyStart: bodyTokIdx, bodyEnd: exprEnd, isExprBody: true, endIdx: exprEnd };
    }
  }
  return null;
}

function findExprEnd(tokens, start, limit) {
  let p = 0, b = 0, c = 0;
  for (let i = start; i < limit; i++) {
    const t = tokens[i];
    if (t.value === '(') p++;
    else if (t.value === ')') { if (p === 0) return i; p--; }
    else if (t.value === '[') b++;
    else if (t.value === ']') { if (b === 0) return i; b--; }
    else if (t.value === '{' || t.type === 'tpl_expr_start') c++;
    else if (t.value === '}' || t.type === 'tpl_expr_end') { if (c === 0) return i; c--; }
    else if (p === 0 && b === 0 && c === 0 && (t.value === ';' || t.value === ',')) return i;
  }
  return limit;
}

function classifyCallAt(tokens, idx) {
  const t = tokens[idx];
  if (t.type !== 'id' || idx + 1 >= tokens.length || tokens[idx + 1].value !== '(') return null;
  const closeP = findMatching(tokens, idx + 1, '(', ')');
  if (closeP === -1) return null;
  const name = t.value;
  let kind = 'bare';
  if (idx >= 1 && (tokens[idx - 1].value === '.' || tokens[idx - 1].value === '?.')) {
    if (idx >= 2 && tokens[idx - 2].value === 'this') {
      kind = 'this';
    } else if (idx >= 2 && tokens[idx - 2].value === 'exports') {
      if (idx >= 4 && tokens[idx - 3].value === '.' && tokens[idx - 4].value === 'module') {
        kind = 'module.exports';
      } else {
        kind = 'exports';
      }
    } else {
      kind = 'member';
    }
  }
  return { name, kind, openParen: idx + 1, closeParen: closeP, line: t.line };
}

function isSameFileCall(call, funcs) {
  return (call.kind === 'bare' || call.kind === 'this' || call.kind === 'module.exports' || call.kind === 'exports') && funcs.has(call.name);
}

function exprHasIdent(tokens, start, end, identSet) {
  for (let i = start; i < end; i++) {
    const t = tokens[i];
    if (t.value === 'this' && i + 2 < end && tokens[i + 1].value === '.' && tokens[i + 2].type === 'id') {
      if (identSet.has('this.' + tokens[i + 2].value)) return true;
    }
    if (t.type === 'id') {
      if (i > start && (tokens[i - 1].value === '.' || tokens[i - 1].value === '?.')) continue;
      if (i + 1 < end && tokens[i + 1].value === ':' && i > start && (tokens[i - 1].value === '{' || tokens[i - 1].value === ',')) continue;
      if (identSet.has(t.value)) return true;
    }
  }
  return false;
}

function exprRefsMap(tokens, start, end, env) {
  const found = [];
  const seen = new Set();
  function addEntry(entry) {
    if (entry && !entry.closed && !seen.has(entry)) {
      seen.add(entry);
      found.push(entry);
    }
  }
  for (let i = start; i < end; i++) {
    const t = tokens[i];
    if (t.value === 'this' && i + 2 < end && tokens[i + 1].value === '.' && tokens[i + 2].type === 'id') {
      const key = 'this.' + tokens[i + 2].value;
      if (env.has(key)) {
        for (const e of env.get(key)) addEntry(e);
      }
      i += 2;
      continue;
    }
    if (t.type === 'id') {
      if (i > start && (tokens[i - 1].value === '.' || tokens[i - 1].value === '?.')) continue;
      if (i + 1 < end && tokens[i + 1].value === ':' && i > start && (tokens[i - 1].value === '{' || tokens[i - 1].value === ',')) continue;
      if (env.has(t.value)) {
        for (const e of env.get(t.value)) addEntry(e);
      }
    }
  }
  return found;
}

function checkCreatesServer(tokens, start, end, serverHelpers, funcs) {
  for (let i = start; i < end; i++) {
    const call = classifyCallAt(tokens, i);
    if (!call) continue;
    const args = splitTopLevel(tokens, call.openParen + 1, call.closeParen, ',');
    if (call.name === 'createServer' && args.length >= 1) {
      return call.line;
    }
    if (serverHelpers.has(call.name) && isSameFileCall(call, funcs)) {
      return call.line;
    }
  }
  return 0;
}

function findServerHelpers(tokens, funcs) {
  const serverHelpers = new Set();
  let changed = true;
  while (changed) {
    changed = false;
    for (const [name, fn] of funcs) {
      if (serverHelpers.has(name)) continue;
      const line = checkCreatesServer(tokens, fn.bodyStart, fn.bodyEnd, serverHelpers, funcs);
      if (line > 0) {
        serverHelpers.add(name);
        changed = true;
      }
    }
  }
  return serverHelpers;
}

function findClosingHelpers(tokens, funcs) {
  const closingHelpers = new Map();
  let changed = true;
  while (changed) {
    changed = false;
    for (const [name, fn] of funcs) {
      let set = closingHelpers.get(name);
      if (!set) { set = new Set(); closingHelpers.set(name, set); }
      for (let idx = 0; idx < fn.params.length; idx++) {
        if (set.has(idx)) continue;
        const pnames = new Set(fn.params[idx].names);
        if (pnames.size === 0) continue;
        if (rangeClosesAny(tokens, fn.bodyStart, fn.bodyEnd, pnames, closingHelpers, funcs)) {
          set.add(idx);
          changed = true;
        }
      }
    }
  }
  return closingHelpers;
}

function rangeClosesAny(tokens, start, end, nameSet, closingHelpers, funcs) {
  for (let i = start; i < end; i++) {
    const call = classifyCallAt(tokens, i);
    if (!call) continue;
    if (call.name === 'close' && call.kind === 'member' && i >= 2 && (tokens[i - 1].value === '.' || tokens[i - 1].value === '?.')) {
      if (nameSet.has(tokens[i - 2].value)) return true;
      if (i >= 4 && tokens[i - 4].value === 'this' && tokens[i - 3].value === '.' && nameSet.has('this.' + tokens[i - 2].value)) return true;
    }
    if (isSameFileCall(call, funcs) && closingHelpers.has(call.name)) {
      const closedParams = closingHelpers.get(call.name);
      const args = splitTopLevel(tokens, call.openParen + 1, call.closeParen, ',');
      for (const pIdx of closedParams) {
        if (pIdx < args.length && exprHasIdent(tokens, args[pIdx][0], args[pIdx][1], nameSet)) {
          return true;
        }
      }
    }
  }
  return false;
}

function findBlockingHelpers(tokens, funcs) {
  const blockingHelpers = new Map();
  for (const [name] of funcs) blockingHelpers.set(name, new Set());
  let changed = true;
  while (changed) {
    changed = false;
    for (const [name, fn] of funcs) {
      const blockedSet = blockingHelpers.get(name);
      for (let pIdx = 0; pIdx < fn.params.length; pIdx++) {
        if (blockedSet.has(pIdx)) continue;
        const pnames = fn.params[pIdx].names;
        if (pnames.length === 0) continue;
        if (paramReachesBlocking(tokens, fn.bodyStart, fn.bodyEnd, pnames, blockingHelpers, funcs)) {
          blockedSet.add(pIdx);
          changed = true;
        }
      }
    }
  }
  return blockingHelpers;
}

function paramReachesBlocking(tokens, start, end, initialNames, blockingHelpers, funcs) {
  const tainted = new Set(initialNames);
  const envCopy = new Map();
  for (const n of tainted) envCopy.set(n, [{ serverLine: 1, closed: false }]);

  const hits = [];
  analyzeBlock(tokens, start, end, envCopy, funcs, new Set(), blockingHelpers, new Map(), hits, true);
  return hits.length > 0;
}

function isBlockingCall(call, blockingHelpers, funcs) {
  if (BLOCKING_NAMES.has(call.name)) {
    return 'direct';
  }
  if (isSameFileCall(call, funcs) && blockingHelpers.has(call.name) && blockingHelpers.get(call.name).size > 0) {
    return 'helper';
  }
  return null;
}

function cloneEnv(env) {
  const copy = new Map();
  for (const [k, v] of env) copy.set(k, v.slice());
  return copy;
}

function setEnv(env, name, entries) {
  if (!entries || entries.length === 0) {
    env.delete(name);
  } else {
    env.set(name, entries);
  }
}

function analyzeBlock(tokens, start, end, env, funcs, serverHelpers, blockingHelpers, closingHelpers, findings, paramMode) {
  const servers = [];

  function recordClose(name) {
    if (env.has(name)) {
      for (const e of env.get(name)) {
        e.closed = true;
      }
    }
  }

  function scanExpression(eStart, eEnd, curEnv) {
    for (let i = eStart; i < eEnd; i++) {
      const fn = parseFuncValue(tokens, i, eEnd);
      if (fn) {
        const innerEnv = cloneEnv(curEnv);
        for (const p of fn.params) {
          for (const pn of p.names) innerEnv.delete(pn);
        }
        analyzeBlock(tokens, fn.bodyStart, fn.bodyEnd, innerEnv, funcs, serverHelpers, blockingHelpers, closingHelpers, findings, paramMode);
        i = fn.endIdx;
        continue;
      }
      const call = classifyCallAt(tokens, i);
      if (!call) continue;

      if (call.name === 'close' && call.kind === 'member' && i >= 2 && (tokens[i - 1].value === '.' || tokens[i - 1].value === '?.')) {
        if (i >= 4 && tokens[i - 4].value === 'this' && tokens[i - 3].value === '.') {
          recordClose('this.' + tokens[i - 2].value);
        } else {
          recordClose(tokens[i - 2].value);
        }
        const args = splitTopLevel(tokens, call.openParen + 1, call.closeParen, ',');
        for (const [as, ae] of args) scanExpression(as, ae, curEnv);
        i = call.closeParen;
        continue;
      }

      if (!paramMode && isSameFileCall(call, funcs) && closingHelpers.has(call.name)) {
        const closedParams = closingHelpers.get(call.name);
        const args = splitTopLevel(tokens, call.openParen + 1, call.closeParen, ',');
        for (const pIdx of closedParams) {
          if (pIdx < args.length) {
            const refs = exprRefsMap(tokens, args[pIdx][0], args[pIdx][1], curEnv);
            for (const r of refs) r.closed = true;
          }
        }
      }

      const bKind = isBlockingCall(call, blockingHelpers, funcs);
      if (bKind === 'direct') {
        const args = splitTopLevel(tokens, call.openParen + 1, call.closeParen, ',');
        for (const [as, ae] of args) {
          const refs = exprRefsMap(tokens, as, ae, curEnv);
          for (const r of refs) {
            if (!r.closed) {
              findings.push({ serverLine: r.serverLine, callLine: call.line });
            }
          }
        }
      } else if (bKind === 'helper') {
        const blockedParams = blockingHelpers.get(call.name);
        const args = splitTopLevel(tokens, call.openParen + 1, call.closeParen, ',');
        for (const pIdx of blockedParams) {
          if (pIdx < args.length) {
            const refs = exprRefsMap(tokens, args[pIdx][0], args[pIdx][1], curEnv);
            for (const r of refs) {
              if (!r.closed) {
                findings.push({ serverLine: r.serverLine, callLine: call.line });
              }
            }
          }
        }
      }

      if (call.name === 'createServer') {
        i = call.closeParen;
        continue;
      }
      const args = splitTopLevel(tokens, call.openParen + 1, call.closeParen, ',');
      for (const [as, ae] of args) scanExpression(as, ae, curEnv);
      i = call.closeParen;
    }
  }

  function processAssignment(lhsStart, lhsEnd, rhsStart, rhsEnd) {
    const names = extractBindingNames(tokens, lhsStart, lhsEnd);
    const openLine = checkCreatesServer(tokens, rhsStart, rhsEnd, serverHelpers, funcs);
    if (openLine > 0 && !paramMode) {
      const entry = { serverLine: openLine, closed: false };
      servers.push(entry);
      for (const nm of names) setEnv(env, nm, [entry]);
      return;
    }
    scanExpression(rhsStart, rhsEnd, env);
    const refs = exprRefsMap(tokens, rhsStart, rhsEnd, env);
    for (const nm of names) setEnv(env, nm, refs);
  }

  let i = start;
  while (i < end) {
    const t = tokens[i];
    if (t.value === ';') { i++; continue; }

    if (t.value === 'const' || t.value === 'let' || t.value === 'var') {
      let j = i + 1;
      const declStart = j;
      let stmtEnd = findStmtEnd(tokens, j, end);
      const parts = splitTopLevel(tokens, declStart, stmtEnd, ',');
      for (const [ps, pe] of parts) {
        let eq = -1;
        let p = 0, b = 0, c = 0;
        for (let k = ps; k < pe; k++) {
          const tv = tokens[k].value;
          if (tv === '(') p++;
          else if (tv === ')') p--;
          else if (tv === '[') b++;
          else if (tv === ']') b--;
          else if (tv === '{' || tokens[k].type === 'tpl_expr_start') c++;
          else if (tv === '}' || tokens[k].type === 'tpl_expr_end') c--;
          else if (p === 0 && b === 0 && c === 0 && tv === '=') { eq = k; break; }
        }
        if (eq !== -1) {
          processAssignment(ps, eq, eq + 1, pe);
        } else {
          for (const nm of extractBindingNames(tokens, ps, pe)) env.delete(nm);
        }
      }
      i = stmtEnd + 1;
      continue;
    }

    if (t.value === 'function') {
      let j = i + 1;
      if (j < end && tokens[j].type === 'id') j++;
      if (j < end && tokens[j].value === '(') {
        const closeP = findMatching(tokens, j, '(', ')');
        if (closeP !== -1 && closeP + 1 < end && tokens[closeP + 1].value === '{') {
          const closeB = findMatching(tokens, closeP + 1, '{', '}');
          if (closeB !== -1) {
            if (!paramMode) {
              const innerEnv = cloneEnv(env);
              for (const p of parseParamNames(tokens, j, closeP)) {
                for (const pn of p.names) innerEnv.delete(pn);
              }
              analyzeBlock(tokens, closeP + 2, closeB, innerEnv, funcs, serverHelpers, blockingHelpers, closingHelpers, findings, paramMode);
            }
            i = closeB + 1;
            continue;
          }
        }
      }
    }

    if (t.value === '{') {
      const closeB = findMatching(tokens, i, '{', '}');
      if (closeB !== -1) {
        analyzeBlock(tokens, i + 1, closeB, env, funcs, serverHelpers, blockingHelpers, closingHelpers, findings, paramMode);
        i = closeB + 1;
        continue;
      }
    }

    if (t.value === 'try' || t.value === 'finally' || t.value === 'else' || t.value === 'do') {
      i++;
      continue;
    }

    if (t.value === 'if' || t.value === 'while' || t.value === 'for' || t.value === 'switch' || t.value === 'catch') {
      let j = i + 1;
      if (j < end && tokens[j].value === '(') {
        const closeP = findMatching(tokens, j, '(', ')');
        if (closeP !== -1) {
          scanExpression(j + 1, closeP, env);
          i = closeP + 1;
          continue;
        }
      }
      i++;
      continue;
    }

    const stmtEnd = findStmtEnd(tokens, i, end);
    let eq = -1;
    let p = 0, b = 0, c = 0;
    for (let k = i; k < stmtEnd; k++) {
      const tv = tokens[k].value;
      if (tv === '(') p++;
      else if (tv === ')') p--;
      else if (tv === '[') b++;
      else if (tv === ']') b--;
      else if (tv === '{' || tokens[k].type === 'tpl_expr_start') c++;
      else if (tv === '}' || tokens[k].type === 'tpl_expr_end') c--;
      else if (p === 0 && b === 0 && c === 0 && tv === '=') { eq = k; break; }
    }
    if (eq !== -1 && eq > i) {
      processAssignment(i, eq, eq + 1, stmtEnd);
    } else {
      scanExpression(i, stmtEnd, env);
    }
    i = stmtEnd + 1;
  }
}

function findStmtEnd(tokens, start, limit) {
  let p = 0, b = 0, c = 0;
  for (let i = start; i < limit; i++) {
    const t = tokens[i];
    if (t.value === '(') p++;
    else if (t.value === ')') p--;
    else if (t.value === '[') b++;
    else if (t.value === ']') b--;
    else if (t.value === '{' || t.type === 'tpl_expr_start') c++;
    else if (t.value === '}' || t.type === 'tpl_expr_end') c--;
    else if (p === 0 && b === 0 && c === 0 && t.value === ';') return i;
    if (p === 0 && b === 0 && c === 0 && i > start && t.line > tokens[i - 1].line) {
      const prev = tokens[i - 1].value;
      const cur = t.value;
      if (!['=', ',', '.', '?.', '+', '-', '*', '/', '%', '&&', '||', '??', '=>', ':', '?'].includes(prev) &&
          !['.', '?.', '&&', '||', '??', ')', ']', '}', ':'].includes(cur)) {
        return i;
      }
    }
  }
  return limit;
}

function analyzeFile(filePath, absPath) {
  let src;
  try {
    src = fs.readFileSync(absPath, 'utf8');
  } catch {
    return [];
  }
  const checkSrc = src.startsWith('#!') ? '//' + src.slice(2) : src;
  try {
    new vm.Script(checkSrc, { filename: absPath });
  } catch {
    return [];
  }
  const tokens = tokenize(src);
  const funcs = collectFunctions(tokens);
  const serverHelpers = findServerHelpers(tokens, funcs);
  const closingHelpers = findClosingHelpers(tokens, funcs);
  const blockingHelpers = findBlockingHelpers(tokens, funcs);

  const rawFindings = [];
  analyzeBlock(tokens, 0, tokens.length, new Map(), funcs, serverHelpers, blockingHelpers, closingHelpers, rawFindings, false);

  const seen = new Set();
  const out = [];
  for (const f of rawFindings) {
    const key = filePath + ':' + f.callLine + ':' + f.serverLine;
    if (seen.has(key)) continue;
    seen.add(key);
    out.push({ file: filePath, serverLine: f.serverLine, callLine: f.callLine });
  }
  out.sort((a, b) => a.callLine - b.callLine || a.serverLine - b.serverLine);
  return out;
}

let input = '';
process.stdin.setEncoding('utf8');
process.stdin.on('data', chunk => { input += chunk; });
process.stdin.on('end', () => {
  const inp = JSON.parse(input);
  const findings = [];
  for (const f of inp.files || []) {
    findings.push(...analyzeFile(f, path.resolve(f)));
  }
  process.stdout.write('\nKOGEN_BLOCKING_SERVER:' + JSON.stringify(findings) + '\n');
});
`
