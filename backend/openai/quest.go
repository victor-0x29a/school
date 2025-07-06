package openai

import (
	"context"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/param"
)

func OpenaiQuest(quest string, studentAnswer string, correctAnswer string) (string, error) {
	chatCompletion, err := OpenaiClient.Chat.Completions.New(
		context.TODO(), openai.ChatCompletionNewParams{
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage("Você é um avaliador automático de respostas de provas. Responda apenas com 'correta', 'parcialmente correta' ou 'incorreta' e não justifique. Só considere variações semânticas aceitáveis. Ignore erros de digitação leves."),
				openai.UserMessage(fmt.Sprintf("Questão: %s\nResposta do aluno: %s\nResposta correta: %s", quest, studentAnswer, correctAnswer)),
			},
			Model:       openai.ChatModelGPT3_5Turbo,
			Temperature: param.Opt[float64]{Value: 0},
			MaxTokens:   param.Opt[int64]{Value: 10},
		},
	)

	if err != nil {
		return "", err
	}

	answer := chatCompletion.Choices[0].Message.Content

	switch answer {
	case "correta":
		return "correta", nil
	case "parcialmente correta":
		return "parcialmente correta", nil
	case "incorreta":
		return "incorreta", nil
	default:
		return "", fmt.Errorf("resposta inesperada do OpenAI: %s", answer)
	}
}
