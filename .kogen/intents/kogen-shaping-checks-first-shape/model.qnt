// invariant: proseRequiresValidatedChecks
// invariant: failedChecksNeverWriteProse
module checksFirstShape {
  var phase: str
  var checksValid: bool
  var intentWritten: bool

  action init = all {
    phase' = "received",
    checksValid' = false,
    intentWritten' = false,
  }

  action validateChecksPass = all {
    phase == "received",
    phase' = "checks_validated",
    checksValid' = true,
    intentWritten' = false,
  }

  action validateChecksFail = all {
    phase == "received",
    phase' = "failed",
    checksValid' = false,
    intentWritten' = false,
  }

  action writeIntent = all {
    phase == "checks_validated",
    checksValid,
    phase' = "intent_written",
    checksValid' = true,
    intentWritten' = true,
  }

  action step = any {
    validateChecksPass,
    validateChecksFail,
    writeIntent,
  }

  val proseRequiresValidatedChecks = intentWritten implies checksValid
  val failedChecksNeverWriteProse = (phase == "failed") implies (not(intentWritten))
}
