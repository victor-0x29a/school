package openai

import (
	"log"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/victor-0x29a/school/config"
)

var MAX_TOKENS = 10
var OpenaiClient openai.Client

func Init() {
	OpenaiClient = openai.NewClient(option.WithAPIKey(config.Config.OPENAI_SECRET))
	log.Println("OpenAI client initialized successfully")
}
