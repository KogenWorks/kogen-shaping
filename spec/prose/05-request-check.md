# Checking a request on its own

`shape.CheckRequestText` advises before a request is submitted.

- @REQ-1 A defect of @SHP-12 is returned as a finding with no contradictions, no error and no model call, signed in or not.
- @REQ-2 Two complete request lines that the model says contradict are reported in the model's order, each with its line number from 1, or its first number if the line occurs twice, and the model's reason. A pair with text that is not a complete line, exactly as written, is left out.
- @REQ-3 A provider failure of @SHP-4, on the first request or after the model read a file, is an error of exit 4 with no findings and no contradictions. So is a missing sign-in.
- @REQ-4 An answer that stays invalid is an error of exit 1, `request_check_invalid`: a missing list of contradictions or text in its place, an entry that is not an object, a number of quotes other than two, a quote or a reason that is not text or is missing, no tool call, two answers at once, or the same file read over and over. A valid answer after an invalid one is accepted, and `null` counts as an empty list.
- @REQ-5 The check writes only under `.kogen/local/request-checks/`, with a finding, with contradictions and after a provider failure.
