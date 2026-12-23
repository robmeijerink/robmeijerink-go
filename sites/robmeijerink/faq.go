package robmeijerink

import (
	"encoding/json"
	"html/template"
)

type faqItem struct {
	Question string
	Answer   string
}

var faqItems = []faqItem{
	{
		Question: "Waar werk je het liefst aan?",
		Answer:   "Vooral full stack werk aan bedrijfssoftware, API's en koppelingen. Ik help teams die vastlopen op techniek of op de hoeveelheid werk en pak complexe business cases zelfstandig op.",
	},
	{
		Question: "Adviseer je alleen, of bouw je ook zelf?",
		Answer:   "Beide: ik adviseer over architectuur en werk hands-on mee in het team. Full stack, en ik zet het zelf betrouwbaar live met CI/CD.",
	},
	{
		Question: "Kun je meewerken aan bestaande projecten?",
		Answer:   "Ja. PHP/Laravel en Vue zijn een vast onderdeel van mijn werk, naast Go en Rust. Ik werk me snel in een bestaande codebase in.",
	},
	{
		Question: "Hoe borg je de kwaliteit van de code?",
		Answer:   "Met automatische unit- en integratietests die via CI/CD-pipelines bij elke wijziging draaien voordat iets live gaat. Zo komen er minder fouten in productie.",
	},
	{
		Question: "Hoe werk je met AI, en wie controleert de code?",
		Answer:   "AI versnelt het werk, maar ik blijf verantwoordelijk voor de code. Elke wijziging review ik zelf en dek ik af met tests. Zo komt er niets ongecontroleerd in productie.",
	},
	{
		Question: "Hoe functioneer je in een team?",
		Answer:   "Zelfstandig en met afstemming waar nodig. Samen met het team bepaal ik de kern van het probleem en wat als eerste moet. Onderweg houd ik developers gemotiveerd en help ik ze groeien.",
	},
	{
		Question: "Hoe ga je om met verschillen van inzicht?",
		Answer:   "Eerst luisteren, daarna mijn afweging uitleggen. Beargumenteerde andere inzichten zijn welkom. Samen werken we de use case uit en zoeken we de beste optie.",
	},
	{
		Question: "Hoe zorg je dat een team zonder jou verder kan?",
		Answer:   "Ik lever duidelijke, geteste code met complete documentatie. Daarnaast leg ik in een gesprek uit hoe het in elkaar zit.",
	},
}

func faqStructuredData(items []faqItem) template.HTML {
	type answer struct {
		Type string `json:"@type"`
		Text string `json:"text"`
	}

	type question struct {
		Type           string `json:"@type"`
		Name           string `json:"name"`
		AcceptedAnswer answer `json:"acceptedAnswer"`
	}

	entities := make([]question, 0, len(items))

	for _, item := range items {
		entities = append(entities, question{
			Type:           "Question",
			Name:           item.Question,
			AcceptedAnswer: answer{Type: "Answer", Text: item.Answer},
		})
	}

	payload, err := json.Marshal(map[string]any{
		"@context":   "https://schema.org",
		"@type":      "FAQPage",
		"mainEntity": entities,
	})
	if err != nil {
		return ""
	}

	return template.HTML(`<script type="application/ld+json">` + string(payload) + `</script>`)
}
