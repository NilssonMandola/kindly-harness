// Package harness holds the texts that are kindly's effect on an AI. It is importable on purpose, so other tools
// can use the same words.
package harness

import _ "embed"

// Review is what kindly review prints, with {base} for the commit the change starts from and {untracked} for the
// new files git's diff leaves out.
//
//go:embed review.md
var Review string

// Instructions is the section kindly init adds to a project's instructions for agents.
//
//go:embed instructions.md
var Instructions string

// Shift is what kindly shift prints: how to turn a mistake into a check.
//
//go:embed shift.md
var Shift string

// TryReview goes between the brief and a change that kindly try has reviewed again.
//
//go:embed try-review.md
var TryReview string

// TryJudge asks which of those comments say what a reviewer said.
//
//go:embed try-judge.md
var TryJudge string
