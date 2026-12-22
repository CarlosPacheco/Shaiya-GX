package proto

import "strings"

// CharacterNameLetters reports whether a character name has only unaccented
// letters and digits, the original strict rule (0x5326ac). Length is checked
// by each caller.
func CharacterNameLetters(name string) bool {
	for i := 0; i < len(name); i++ {
		b := name[i]
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// GuildNameLetters is the same rule with spaces allowed.
func GuildNameLetters(name string) bool {
	return CharacterNameLetters(strings.ReplaceAll(name, " ", ""))
}
