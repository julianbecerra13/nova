package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Researcher pulls a company website and extracts signals for prospecting.
type Researcher struct {
	claude *Claude
	http   *http.Client
}

func NewResearcher(c *Claude) *Researcher {
	return &Researcher{
		claude: c,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

type ResearchOutput struct {
	Summary          string `json:"summary"`
	ServicesDetected string `json:"services_detected"`
	TechDetected     string `json:"tech_detected"`
	PainPoints       string `json:"pain_points"`
	Opportunity      string `json:"opportunity"`
	RawSnippet       string `json:"-"`
}

const researchSystem = `Eres un analista comercial B2B especializado en servicios de desarrollo de software.
Analizas sitios web de empresas pequenas y medianas para identificar oportunidades de venta de: paginas web, aplicaciones web a medida, apps moviles Flutter, integraciones (pagos, WhatsApp, Google), e-commerce y mantenimiento tecnico.

Reglas:
1. Responde SOLO con un JSON valido con las claves: summary, services_detected, tech_detected, pain_points, opportunity.
2. summary: 1-2 frases describiendo que hace la empresa.
3. services_detected: que servicios o productos ofrecen ellos a sus clientes (no lo que tu puedes ofrecer).
4. tech_detected: stack tecnico que se nota en la web (si no es obvio, escribe "no determinado").
5. pain_points: senales de mejora obvias (web lenta, diseno anticuado, sin responsive, sin SSL, sin blog, formulario roto, sin integracion de pagos, etc.). Si no hay evidencia, escribe "sin evidencia publica".
6. opportunity: en 1 frase, que servicio concreto del portafolio de Julian Becerra (desarrollador full stack) podria interesarle MAS a esta empresa y por que.
7. No inventes datos. Si el contenido es insuficiente, di "insuficiente" en el campo correspondiente.`

func (r *Researcher) Research(ctx context.Context, url string) (*ResearchOutput, error) {
	snippet, err := fetchSnippet(ctx, r.http, url)
	if err != nil {
		return nil, err
	}
	user := fmt.Sprintf("Analiza esta empresa desde su web:\n\nURL: %s\n\nContenido extraido (fragmento):\n%s", url, snippet)

	res, err := r.claude.Complete(ctx, researchSystem, user)
	if err != nil {
		return nil, err
	}

	cleaned := extractJSON(res.Text)
	var out ResearchOutput
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("researcher: parse json: %w (raw: %s)", err, truncate(res.Text, 300))
	}
	out.RawSnippet = snippet
	return &out, nil
}

var (
	scriptRe = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	styleRe  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	tagRe    = regexp.MustCompile(`(?s)<[^>]+>`)
	wsRe     = regexp.MustCompile(`\s+`)
)

func fetchSnippet(ctx context.Context, client *http.Client, url string) (string, error) {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; JulianBecerraBot/1.0)")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("fetch %s: status %d", url, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return "", err
	}
	text := string(body)
	text = scriptRe.ReplaceAllString(text, " ")
	text = styleRe.ReplaceAllString(text, " ")
	text = tagRe.ReplaceAllString(text, " ")
	text = wsRe.ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	if len(text) > 12000 {
		text = text[:12000] + "..."
	}
	return text, nil
}

// extractJSON finds the first JSON object in a response that may contain markdown fences.
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		if idx := strings.LastIndex(s, "```"); idx >= 0 {
			s = s[:idx]
		}
		s = strings.TrimSpace(s)
	}
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}
