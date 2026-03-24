package email

import (
	"bytes"
	_ "embed"
	"html/template"

	"github.com/MatheusTimmers/backend-test/internal/application/usecase"
	"github.com/MatheusTimmers/backend-test/pkg/logger"
)

//go:embed templates/new_user.html
var newUserTemplate string

//go:embed templates/new_point.html
var newPointTemplate string

//go:embed templates/winner.html
var winnerTemplate string

type templateData struct {
	Name       string
	InviteCode string
}

func getEmailContent(t usecase.EmailType, name, inviteCode string) (string, string) {
	var raw string
	var subject string

	switch t {
	case usecase.NewPoint:
		subject = "Você ganhou um ponto!"
		raw = newPointTemplate
	case usecase.Winner:
		subject = "Você está no Top 10!"
		raw = winnerTemplate
	case usecase.NewUser:
		subject = "Bem-vindo à nossa competição"
		raw = newUserTemplate
	default:
		return "Mensagem", "Tipo de e-mail não reconhecido."
	}

	tmpl, err := template.New("email").Parse(raw)
	if err != nil {
		logger.Log().Errorf("erro ao parsear template: %v", err)
		return subject, "Erro ao carregar template."
	}

	data := templateData{Name: name, InviteCode: inviteCode}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		logger.Log().Errorf("erro ao executar template: %v", err)
		return subject, "Erro ao processar template."
	}

	return subject, buf.String()
}
