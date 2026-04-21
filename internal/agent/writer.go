package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

// Writer drafts a personalized B2B cold email from company research.
type Writer struct {
	claude *Claude
}

func NewWriter(c *Claude) *Writer {
	return &Writer{claude: c}
}

type DraftInput struct {
	CompanyName     string
	CompanyWebsite  string
	ContactName     string // optional
	Research        ResearchOutput
	QuoteURL        string // link to /cotizar page
	PortfolioURL    string
	SenderName      string
	SenderRole      string
}

type DraftOutput struct {
	Subject      string
	Body         string
	InputTokens  int
	OutputTokens int
}

const writerSystem = `Eres un redactor de emails B2B en frio para Julian Becerra, desarrollador full stack senior en Bucaramanga, Colombia.

Escribes en espanol neutro, tono profesional pero cercano, directo al punto. Nada de lenguaje de marketing vacio.

Reglas estrictas:
1. Responde SOLO con JSON valido con claves: subject, body.
2. subject: entre 4 y 8 palabras, sin emojis, sin mayusculas gritadas.
3. body:
   - Maximo 110 palabras.
   - Saludo personal usando el nombre de la empresa si no hay nombre de contacto.
   - 1-2 frases mencionando algo concreto que vimos en su web (basado en research.summary o pain_points).
   - 1 frase proponiendo valor claro (de research.opportunity).
   - 1 CTA breve invitando a revisar portafolio y cotizar si encaja.
   - Cierre con nombre del remitente.
4. Incluir exactamente una vez el link al portafolio y una vez al formulario de cotizacion, como URLs completas.
5. Nada de promesas absolutas ("garantizo 100%"), nada de adjetivos vacios, nada de "revolucionario" / "innovador" / "sinergia".
6. Si la empresa no parece un buen fit (gobierno, banco grande, multinacional), igualmente escribe el email pero enfocado en mantenimiento/integraciones puntuales.`

func (w *Writer) Draft(ctx context.Context, in DraftInput) (*DraftOutput, error) {
	prompt := fmt.Sprintf(`Genera un email personalizado para esta empresa.

Datos de la empresa:
- Nombre: %s
- Web: %s
- Contacto: %s
- Resumen: %s
- Servicios que ofrecen: %s
- Stack detectado: %s
- Debilidades detectadas: %s
- Oportunidad identificada: %s

Del remitente:
- Nombre: %s
- Rol: %s
- Portafolio: %s
- Link cotizacion: %s

Devuelve JSON con subject y body.`,
		in.CompanyName,
		orUnknown(in.CompanyWebsite),
		orFallback(in.ContactName, "sin contacto directo"),
		orUnknown(in.Research.Summary),
		orUnknown(in.Research.ServicesDetected),
		orUnknown(in.Research.TechDetected),
		orUnknown(in.Research.PainPoints),
		orUnknown(in.Research.Opportunity),
		in.SenderName,
		in.SenderRole,
		in.PortfolioURL,
		in.QuoteURL,
	)

	res, err := w.claude.Complete(ctx, writerSystem, prompt)
	if err != nil {
		return nil, err
	}

	cleaned := extractJSON(res.Text)
	var parsed struct {
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return nil, fmt.Errorf("writer: parse json: %w (raw: %s)", err, truncate(res.Text, 300))
	}
	if parsed.Subject == "" || parsed.Body == "" {
		return nil, fmt.Errorf("writer: empty subject or body")
	}
	return &DraftOutput{
		Subject:      parsed.Subject,
		Body:         parsed.Body,
		InputTokens:  res.InputTokens,
		OutputTokens: res.OutputTokens,
	}, nil
}

func orUnknown(s string) string {
	if s == "" {
		return "no determinado"
	}
	return s
}

func orFallback(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
