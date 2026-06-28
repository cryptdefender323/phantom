package encoders


import (
	"strings"

	"github.com/cryptdefender3232/phantom/implant/phantom/util"
)

var dictionary map[int][]string

var rawEnglishDictionary []string

func getEnglishDictionary() []string {
	return rawEnglishDictionary
}

type EnglishEncoder struct{}

func (e EnglishEncoder) Encode(data []byte) ([]byte, error) {
	if dictionary == nil {
		buildDictionary()
	}
	words := []string{}
	for _, b := range data {
		possibleWords := dictionary[int(b)]
		index := util.Intn(len(possibleWords))
		words = append(words, possibleWords[index])
	}
	return []byte(strings.Join(words, " ")), nil
}

func (e EnglishEncoder) Decode(words []byte) ([]byte, error) {
	wordList := strings.Split(string(words), " ")
	data := []byte{}
	for _, word := range wordList {
		word = strings.TrimSpace(word)
		if len(word) == 0 {
			continue
		}
		byteValue := sumWord(word)
		data = append(data, byte(byteValue))
	}
	return data, nil
}

func buildDictionary() {
	dictionary = map[int][]string{}
	for _, word := range getEnglishDictionary() {
		word = strings.TrimSpace(word)
		sum := sumWord(word)
		dictionary[sum] = append(dictionary[sum], word)
	}
}

func sumWord(word string) int {
	sum := 0
	for _, char := range word {
		sum += int(char)
	}
	return sum % 256
}
