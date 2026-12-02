package shell

// allFeatures enables every feature the shell init scripts react to, so the
// per-shell tests can assert the full generated feature block.
var allFeatures = Tooltips | LineError | Transient | Jobs | FTCSMarks | PromptMark | RPrompt | CursorPositioning | Daemon
