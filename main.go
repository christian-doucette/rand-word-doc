package main

import (
	"github.com/gingfrederik/docx"
	"github.com/tjarratt/babble"
	"time"
	"fmt"
)

// will later add these as arguments
const numWordsPerDoc = 500
const numDocs = 5


func main() {
	unixTimestmap := time.Now().Unix()

	for i := 0; i < numDocs; i++ {
		filename := fmt.Sprintf("./rand-word-doc-%d-pt%d.docx", unixTimestmap, i)
		createRandWordDoc(filename, numWordsPerDoc)
	}
}


func createRandWordDoc(filename string, numWords int) {
	f := docx.NewFile()
	para := f.AddParagraph()

	para.AddText(getRandomWords(numWords))

	err := f.Save(filename)

	if err != nil {
		panic(err)
	}
}


// returns numWords random words separated by newlines in a single string
func getRandomWords(numWords int) string {
	babbler := babble.NewBabbler()

	babbler.Separator = "\n"
	babbler.Count = numWords

	return babbler.Babble()
}
