package core

import (
	"context"
	"time"

	"overtex/internal/assist"
)

// AssistStatus diz se o assistente IA está ativo (S13). Nunca devolve a chave.
func (s *Service) AssistStatus() assist.Status { return s.Assist.Status() }

// AssistConfigure grava a chave do usuário (vazia = mantém) e o consentimento.
func (s *Service) AssistConfigure(apiKey string, consent bool) (assist.Status, error) {
	return s.Assist.Configure(apiKey, consent)
}

// AssistDisable apaga chave e consentimento.
func (s *Service) AssistDisable() (assist.Status, error) { return s.Assist.Disable() }

// AssistPreview mostra exatamente o texto que sairá da máquina (S13 CA2).
func (s *Service) AssistPreview(question, excerpt string) assist.Preview {
	return assist.BuildPreview(question, excerpt)
}

// AssistAsk envia a pergunta (só com chave e consentimento).
func (s *Service) AssistAsk(question, excerpt string) (assist.Answer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return s.Assist.Ask(ctx, question, excerpt)
}
