// Package assist é o assistente IA opcional do TeXpert (S13, D-015).
// Desligado por padrão: só chama a API com chave do próprio usuário e
// consentimento explícito. Envia apenas a pergunta e o trecho escolhido.
package assist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Model é o modelo usado nas respostas.
const Model = "claude-opus-5-5"

// SystemPrompt são as instruções fixas do OverTex (também mostradas ao usuário).
const SystemPrompt = `Você é o TeXpert, assistente de LaTeX do editor OverTex, para estudantes de mestrado que conhecem pouco LaTeX.
Responda em português do Brasil, de forma curta e prática.
Quando sugerir LaTeX, use comandos convencionais (abnTeX2 e normas ABNT quando o documento for acadêmico brasileiro) e mostre o trecho pronto num bloco de código.
Se a pergunta depender de algo que não está no trecho enviado, diga o que falta em vez de supor.`

// maxExcerpt limita o trecho enviado (o usuário vê o corte na prévia).
const maxExcerpt = 6000

// Settings ficam em ~/.config/overtex/assist.json (fora dos projetos).
type Settings struct {
	APIKey  string `json:"apiKey"`
	Consent bool   `json:"consent"`
}

// Status é o que a interface pode saber (nunca a chave).
type Status struct {
	Enabled bool   `json:"enabled"`
	HasKey  bool   `json:"hasKey"`
	Consent bool   `json:"consent"`
	Model   string `json:"model"`
}

// Preview mostra exatamente o que sairá da máquina.
type Preview struct {
	System  string `json:"system"`
	Message string `json:"message"`
}

// Answer é a resposta do assistente.
type Answer struct {
	Text string `json:"text"`
}

// Assistant guarda configuração e cliente.
type Assistant struct {
	path    string
	BaseURL string // testes apontam para servidor falso
	mu      sync.Mutex
}

// New usa dir para guardar a configuração ("" = pasta de config do usuário).
func New(dir string) *Assistant {
	if dir == "" {
		if d, err := os.UserConfigDir(); err == nil {
			dir = filepath.Join(d, "overtex")
		} else {
			dir = filepath.Join(os.TempDir(), "overtex")
		}
	}
	return &Assistant{path: filepath.Join(dir, "assist.json")}
}

func (a *Assistant) load() Settings {
	var s Settings
	if b, err := os.ReadFile(a.path); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

// Status devolve o estado atual.
func (a *Assistant) Status() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.load()
	return Status{Enabled: s.APIKey != "" && s.Consent, HasKey: s.APIKey != "", Consent: s.Consent, Model: Model}
}

// Configure grava a chave (vazia = mantém a atual) e o consentimento.
func (a *Assistant) Configure(apiKey string, consent bool) (Status, error) {
	a.mu.Lock()
	s := a.load()
	if k := strings.TrimSpace(apiKey); k != "" {
		s.APIKey = k
	}
	s.Consent = consent
	err := a.save(s)
	a.mu.Unlock()
	return a.Status(), err
}

// Disable apaga a chave e o consentimento.
func (a *Assistant) Disable() (Status, error) {
	a.mu.Lock()
	err := a.save(Settings{})
	a.mu.Unlock()
	return a.Status(), err
}

func (a *Assistant) save(s Settings) error {
	if err := os.MkdirAll(filepath.Dir(a.path), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(a.path, b, 0o600)
}

// BuildPreview monta a mensagem que será enviada (pergunta + trecho).
func BuildPreview(question, excerpt string) Preview {
	q := strings.TrimSpace(question)
	msg := "Pergunta: " + q
	if ex := strings.TrimSpace(excerpt); ex != "" {
		if len(ex) > maxExcerpt {
			ex = ex[:maxExcerpt] + "\n% [trecho cortado]"
		}
		msg += "\n\nTrecho do meu documento LaTeX:\n```latex\n" + ex + "\n```"
	}
	return Preview{System: SystemPrompt, Message: msg}
}

// ErrDisabled: sem chave ou sem consentimento nada é enviado (S13 CA1).
var ErrDisabled = errors.New("assistente IA desativado: informe sua chave e autorize o envio")

// Ask envia a pergunta. Só funciona com chave e consentimento.
func (a *Assistant) Ask(ctx context.Context, question, excerpt string) (Answer, error) {
	a.mu.Lock()
	s := a.load()
	a.mu.Unlock()
	if s.APIKey == "" || !s.Consent {
		return Answer{}, ErrDisabled
	}
	if strings.TrimSpace(question) == "" {
		return Answer{}, errors.New("escreva sua pergunta")
	}
	p := BuildPreview(question, excerpt)
	opts := []option.RequestOption{option.WithAPIKey(s.APIKey)}
	if a.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(a.BaseURL))
	}
	client := anthropic.NewClient(opts...)
	resp, err := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     Model,
		MaxTokens: 16000,
		System:    []anthropic.BetaTextBlockParam{{Text: p.System}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(p.Message)),
		},
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
		// recusa por política: o servidor tenta outro modelo na mesma chamada
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	})
	if err != nil {
		return Answer{}, friendly(err)
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return Answer{}, errors.New("o assistente não pôde responder a esta pergunta")
	}
	var b strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			b.WriteString(t.Text)
		}
	}
	return Answer{Text: strings.TrimSpace(b.String())}, nil
}

// friendly traduz erros comuns da API.
func friendly(err error) error {
	var apierr *anthropic.Error
	if errors.As(err, &apierr) {
		switch apierr.StatusCode {
		case 401, 403:
			return errors.New("chave de API inválida ou sem permissão")
		case 429:
			return errors.New("limite de uso da API atingido; tente de novo em instantes")
		case 400:
			return fmt.Errorf("a API recusou o pedido: %s", apierr.Error())
		default:
			if apierr.StatusCode >= 500 {
				return errors.New("serviço da IA indisponível no momento; tente mais tarde")
			}
		}
	}
	return fmt.Errorf("falha ao falar com o assistente: %w", err)
}
