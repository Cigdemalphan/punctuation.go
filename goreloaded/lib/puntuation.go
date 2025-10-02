package lib

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Capitalise a string
func Capitalise(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	if runes[0] >= 'a' && runes[0] <= 'z' {
		runes[0] -= 32
	}
	return string(runes)
}

// Transform to (up), (low), or (cap) the number of words in a string, indicated by a number
// following the tags up, low or cap: (up, 3)
func Capitalise(word string) string {
    if len(word) == 0 {
        return word
    }
    return strings.ToUpper(string(word[0])) + strings.ToLower(word[1:])
}

func TransformText(input string) string {
    words := strings.Fields(input)
    var result []string
    tagPattern := regexp.MustCompile(`\((low|up|cap),<(\d+)>\)`)

    for i := 0; i < len(words); i++ {
        match := tagPattern.FindStringSubmatch(words[i])
        if match != nil {
            typ := match[1]
            count, _ := strconv.Atoi(match[2])
            start := i - count
            if start < 0 {
                start = 0
            }

            for j := start; j < i; j++ {
                switch typ {
                case "low":
                    words[j] = strings.ToLower(words[j])
                case "up":
                    words[j] = strings.ToUpper(words[j])
                case "cap":
                    words[j] = Capitalise(words[j])
                }
            }
            continue // skip adding the tag to result
        }
        result = append(result, words[i])
    }

    return strings.Join(result, " ")
}

func main() {
    text := "This is a SAMPLE text to be transformed (low,<3>) and then continued (cap,<2>) with more words."
    fmt.Println(TransformText(text))
}

// Fix spacing around punctuation: . , ! ? : ;
func FixPunctuation(text string) string {
	// Regex: Remove space before punctuation
	re := regexp.MustCompile(`\s+([.,!?;:])`)
	text = re.ReplaceAllString(text, "$1")

	// Ensure one space after punctuation (if not end of string)
	re = regexp.MustCompile(`([.,!?;:])([^\s'")\]}])`)
	text = re.ReplaceAllString(text, "$1 $2")
ls
	return text
}

// Fix paired single quotes: wrap words like 'word' with no spaces
func FixQuotes(text string) string {
	// Trim spaces inside paired single quotes
	re := regexp.MustCompile(`'\s*(\w+)\s*'`)
	return re.ReplaceAllString(text, "'$1'")
}

// Change "a" to "an" before words that start with vowel or 'h'
func FixIndefiniteArticle(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		if strings.ToLower(words[i]) == "a" {
			next := strings.ToLower(words[i+1])
			if StartsWithVowelOrH(next) {
				words[i] = "an"
			}
		}
	}
	return strings.Join(words, " ")
}

// Helper: Check if word starts with a vowel or 'h'
func StartsWithVowelOrH(word string) bool {
	if len(word) == 0 {
		return false
	}
	start := word[0]
	return start == 'a' || start == 'e' || start == 'i' || start == 'o' || start == 'u' || start == 'h'
}
