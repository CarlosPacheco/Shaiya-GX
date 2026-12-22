package textwire

import (
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
)

// Text written before UTF-8 does not name its code page, so each text is
// recognized by how its bytes are arranged. GX Studio applies the same rules
// in gx_items/legacy_text.py; keep both in step.
func legacyEncoding(b []byte) encoding.Encoding {
	switch {
	case isJapanese(b):
		return japanese.ShiftJIS
	case isKorean(b):
		return korean.EUCKR
	case ownWords(b) && isThai(b):
		return charmap.Windows874
	case ownWords(b) && isGreek(b):
		return charmap.Windows1253
	case ownWords(b) && isCyrillic(b):
		return charmap.Windows1251
	case isTurkish(b):
		return charmap.Windows1254
	}
	return charmap.Windows1252
}

type byteSet [256]bool

// set takes inclusive pairs of bounds.
func set(bounds ...byte) *byteSet {
	var s byteSet
	for i := 0; i < len(bounds); i += 2 {
		for c := int(bounds[i]); c <= int(bounds[i+1]); c++ {
			s[c] = true
		}
	}
	return &s
}

func (s *byteSet) with(o *byteSet) *byteSet {
	r := *s
	for i, v := range o {
		r[i] = r[i] || v
	}
	return &r
}

func (s *byteSet) all(b []byte) bool {
	for _, c := range b {
		if !s[c] {
			return false
		}
	}
	return true
}

var (
	// ASCII plus the quotes, dashes, ellipsis and similar signs shared by the
	// Windows code pages.
	plainSigns = set(0, 0x7f, 0x82, 0x82, 0x84, 0x85, 0x8b, 0x8b, 0x91, 0x97, 0x99, 0x99, 0x9b, 0x9b, 0xa0, 0xa0,
		0xa7, 0xa7, 0xa9, 0xa9, 0xab, 0xab, 0xad, 0xae, 0xb0, 0xb1, 0xb5, 0xb5, 0xb7, 0xb7, 0xbb, 0xbb)
	cyrillicText = plainSigns.with(set(0xa1, 0xa2, 0xa5, 0xa5, 0xa8, 0xa8, 0xaa, 0xaa, 0xaf, 0xaf, 0xb2, 0xb4, 0xb8, 0xba, 0xbf, 0xff))
	greekText    = plainSigns.with(set(0xa2, 0xa2, 0xb8, 0xba, 0xbc, 0xbc, 0xbe, 0xfe))
	turkishText  = plainSigns.with(set(0xc2, 0xc2, 0xc7, 0xc7, 0xce, 0xce, 0xd0, 0xd0, 0xd6, 0xd6, 0xdb, 0xde, 0xe2, 0xe2,
		0xe7, 0xe7, 0xee, 0xee, 0xf0, 0xf0, 0xf6, 0xf6, 0xfb, 0xfe))
	latin       = set('A', 'Z', 'a', 'z')
	thaiFree    = set(0, 0x7f, 0x85, 0x85, 0x91, 0x97, 0xa0, 0xa0, 0xcf, 0xd0, 0xd2, 0xd3, 0xdf, 0xdf, 0xe5, 0xe6, 0xef, 0xfb)
	thaiMark    = set(0xd1, 0xd1, 0xd4, 0xda, 0xe7, 0xee)
	thaiVowel   = set(0xd0, 0xd9)
	thaiOnly    = set(0xa1, 0xa7, 0xa9, 0xb7, 0xb9, 0xbf)
	turkishOwn  = set(0xd0, 0xd0, 0xdd, 0xde, 0xf0, 0xf0, 0xfd, 0xfe)
	turkishEdge = set(0xdd, 0xde, 0xfd, 0xfe)
	turkishPre  = latin.with(set(0xc7, 0xc7, 0xd6, 0xd6, 0xdc, 0xdc, 0xe7, 0xe7, 0xf6, 0xf6, 0xfc, 0xfc))
	turkishPost = latin.with(set(0xe7, 0xe7, 0xf6, 0xf6, 0xfc, 0xfc))
)

func isJapanese(b []byte) bool {
	text, err := japanese.ShiftJIS.NewDecoder().Bytes(b)
	if err != nil {
		return false
	}
	kana, high := 0, 0
	for _, r := range string(text) {
		switch {
		case r == '\uFFFD':
			return false
		case r >= 0x3041 && r <= 0x30fe:
			kana++
			high++
		case r >= 0x80:
			high++
		}
	}
	return kana >= 2 && kana*5 >= high
}

// isKorean reports whether at least four of every five characters are common
// Hangul. A lone syllable inside a Latin word is an accented capital pair.
func isKorean(b []byte) bool {
	hangul, other, word, previous := 0, 0, false, false
	for i := 0; i < len(b); {
		if b[i] < 0x80 {
			previous = false
			i++
			continue
		}
		if i+1 >= len(b) {
			return false
		}
		common := b[i] >= 0xb0 && b[i] <= 0xc8 && b[i+1] >= 0xa1
		switch {
		case common:
			hangul++
			word = word || previous || (i == 0 || !latin[b[i-1]]) && (i+2 >= len(b) || !latin[b[i+2]])
		case b[i] >= 0xa1 && b[i] <= 0xac && b[i+1] >= 0xa1: // signs, digits and other alphabets
		default:
			other++
		}
		previous = common
		i += 2
	}
	if !word || hangul < 4*other {
		return false
	}
	text, err := korean.EUCKR.NewDecoder().Bytes(b)
	if err != nil {
		return false
	}
	for _, r := range string(text) {
		if r == '\uFFFD' {
			return false
		}
	}
	return true
}

// ownWords reports whether the high bytes form words of their own. Western
// languages mix a few accented letters into Latin words.
func ownWords(b []byte) bool {
	own, mixed, longest, anyLatin := 0, 0, 0, false
	for i := 0; i < len(b); {
		if plainSigns[b[i]] && !latin[b[i]] {
			i++
			continue
		}
		high, hasLatin := 0, false
		for ; i < len(b) && (!plainSigns[b[i]] || latin[b[i]]); i++ {
			if latin[b[i]] {
				hasLatin = true
			} else {
				high++
			}
		}
		anyLatin = anyLatin || hasLatin
		if hasLatin {
			mixed += high
		} else {
			own += high
			longest = max(longest, high)
		}
	}
	need := 2
	if anyLatin {
		need = 3
	}
	return own > 3*mixed && longest >= need
}

func thaiConsonant(c byte) bool { return c >= 0xa1 && c <= 0xce }

// Thai marks follow a consonant and its leading vowels precede one.
func isThai(b []byte) bool {
	vowel, only, stacked := false, false, false
	for i, c := range b {
		only = only || thaiOnly[c]
		after := i > 0 && thaiConsonant(b[i-1])
		switch {
		case thaiConsonant(c):
			stacked = true
			continue
		case thaiMark[c]:
			if !stacked {
				return false
			}
			vowel = vowel || after && thaiVowel[c]
			continue
		case c >= 0xe0 && c <= 0xe4:
			if i+1 >= len(b) || !thaiConsonant(b[i+1]) {
				return false
			}
			vowel = true
		case !thaiFree[c]:
			return false
		}
		stacked = false
		vowel = vowel || after && (c == 0xd0 || c == 0xd2 || c == 0xd3)
	}
	return vowel && only
}

// Accented vowels sit inside nearly every Greek word. In Windows-1251 these
// bytes are capitals, which do not follow a small letter.
func isGreek(b []byte) bool {
	if !greekText.all(b) {
		return false
	}
	for i := 1; i < len(b); i++ {
		if b[i] >= 0xdc && b[i] <= 0xdf && b[i-1] >= 0xe1 && (i+1 == len(b) || b[i+1] < 0xc0 || b[i+1] > 0xdb) {
			return true
		}
	}
	return false
}

func isCyrillic(b []byte) bool {
	if !cyrillicText.all(b) {
		return false
	}
	letters, high, capitals := 0, 0, 0
	for i, c := range b {
		if c >= 0xa1 {
			high++
		}
		if c >= 0xc0 || c == 0xa8 || c == 0xb2 || c == 0xb3 || c == 0xb8 { // with Ё, І, і and ё
			letters++
		}
		if i > 0 && b[i-1] >= 0xe0 && c >= 0xc0 && c <= 0xdf {
			capitals++
		}
	}
	return letters*3 >= 2*high && capitals*10 <= letters
}

func isTurkish(b []byte) bool {
	if !turkishText.all(b) {
		return false
	}
	for i := 1; i < len(b); i++ {
		if turkishPre[b[i-1]] && turkishOwn[b[i]] || turkishEdge[b[i-1]] && turkishPost[b[i]] {
			return true
		}
	}
	return false
}
