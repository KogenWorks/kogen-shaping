module approval {
  var version: int
  var base: int
  var approvedVersion: int
  var approvedBase: int
  var last: str
  var refused: bool

  val ready = approvedVersion == version and approvedBase == base
  val moved = approvedVersion >= 0 and approvedBase != base and approvedVersion != version

  action init = all {
    version' = 0, base' = 0, approvedVersion' = -1, approvedBase' = -1, last' = "init", refused' = false,
  }

  action approve = all {
    last' = "approve",
    refused' = moved,
    approvedVersion' = if (moved) approvedVersion else version,
    approvedBase' = if (moved) approvedBase else base,
    version' = version, base' = base,
  }

  action approveOld = all {
    version > 0,
    last' = "approveOld",
    refused' = true,
    version' = version, base' = base, approvedVersion' = approvedVersion, approvedBase' = approvedBase,
  }

  action edit = all {
    version < 3,
    last' = "edit", refused' = false, version' = version + 1,
    base' = base, approvedVersion' = approvedVersion, approvedBase' = approvedBase,
  }

  action commit = all {
    base < 3,
    last' = "commit", refused' = false, base' = base + 1,
    version' = version, approvedVersion' = approvedVersion, approvedBase' = approvedBase,
  }

  action step = any { approve, approveOld, edit, commit }

  val readyIsCurrent = ready implies (approvedVersion >= 0)
}
