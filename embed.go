package slopguard

import "embed"

// BundledSkills embeds the progressive-disclosure SKILL.md pack into the binary.
//
//go:embed skills/*/*.md
var BundledSkills embed.FS
