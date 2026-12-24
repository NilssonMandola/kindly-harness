// Package harness holds the two texts that are kindly's effect on an AI. It is importable on purpose, so other tools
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
