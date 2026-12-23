package robmeijerink

import (
	"fmt"
	"html/template"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/robmeijerink/robmeijerink-go/internal/web"
)

func Setup(router *web.DomainRouter) {
	router.Get("/workstation-setup", workstationSetup)

	router.Get("/", home)
	router.Get("/expertise", work)
	// router.Get("/blog", blog)

	router.Get("/llms-full.txt", llmsFull)
	router.Get("/sitemap.xml", sitemap)
}

func home(c fiber.Ctx) error {
	jsonLd := template.HTML(`
	<script type="application/ld+json">
	{
      "@context": "https://schema.org",
      "@type": "ProfilePage",
      "mainEntity": {
        "@type": "Person",
        "name": "Rob Meijerink",
        "jobTitle": "Senior Software Engineer · Full Stack",
        "url": "https://robmeijerink.nl",
        "image": "https://robmeijerink.nl/assets/img/og-rob-meijerink.jpg",
        "knowsAbout": [
          "Full stack development",
          "PHP",
          "Laravel",
          "TypeScript",
          "Vue.js",
          "React",
          "API-koppelingen",
          "Procesautomatisering",
          "Go",
          "Rust",
          "Python",
          "Software architectuur",
          "Microservices",
          "DevOps",
          "Infrastructure as Code",
          "CI/CD",
          "Docker",
          "Kubernetes",
          "Terraform",
          "GitOps"
        ],
        "worksFor": {
          "@type": "Organization",
          "name": "Visma"
        },
        "sameAs": [
          "https://linkedin.com/in/robm89",
          "https://github.com/robmeijerink"
        ]
      }
    }
	</script>
	`)

	return web.Render(c, "home", fiber.Map{
		"Title":           "Senior Software Engineer · Full Stack | Rob Meijerink",
		"MetaDescription": "Senior full stack developer. Bedrijfssoftware, API's en koppelingen in Laravel, Vue, TypeScript, Go en Rust, betrouwbaar live met CI/CD.",
		"Keywords":        "Tech Lead, Full Stack Developer, Software Engineer, PHP, Laravel, Vue.js, React, TypeScript, API, koppelingen, automatisering, Go, Golang, Rust, Python, DevOps, CI/CD, Docker, Kubernetes",
		"StructuredData":  jsonLd + faqStructuredData(faqItems),
		"FAQ":             faqItems,
	})
}

func work(c fiber.Ctx) error {
	jsonLd := template.HTML(`
	<script type="application/ld+json">
	{
	  "@context": "https://schema.org",
	  "@type": "ProfilePage",
	  "breadcrumb": {
	    "@type": "BreadcrumbList",
	    "itemListElement": [{
	      "@type": "ListItem",
	      "position": 1,
	      "name": "Home",
	      "item": "https://robmeijerink.nl"
	    },{
	      "@type": "ListItem",
	      "position": 2,
	      "name": "Expertise"
	    }]
	  },
	  "mainEntity": {
	    "@type": "Person",
	    "name": "Rob Meijerink",
	    "jobTitle": "Senior Software Engineer · Full Stack",
	    "url": "https://robmeijerink.nl",
	    "knowsAbout": [
	      "Full stack development",
	      "PHP",
	      "Laravel",
	      "API-koppelingen",
	      "Procesautomatisering",
	      "Go",
	      "Rust",
	      "Python",
	      "Systeem architectuur",
	      "DevOps",
	      "Docker",
	      "Kubernetes",
	      "Terraform",
	      "GitOps",
	      "CI/CD",
	      "Domain Driven Design",
	      "Event Sourcing",
	      "TypeScript",
	      "Vue.js",
	      "React"
	    ],
	    "worksFor": {
	      "@type": "Organization",
	      "name": "Visma"
	    },
	    "sameAs": [
	      "https://linkedin.com/in/robm89",
	      "https://github.com/robmeijerink"
	    ]
	  }
	}
	</script>
	`)

	return web.Render(c, "work", fiber.Map{
		"Title":           "Senior Full Stack Developer: expertise en loopbaan | Rob Meijerink",
		"MetaDescription": "Senior full stack developer: backends en API's in PHP/Laravel, Go en Rust, frontends in Vue en React, koppelingen en betrouwbare releases.",
		"Keywords":        "Full Stack Developer, Software Engineer, Tech Lead, Ervaring, CV, API, koppelingen, DevOps, Systeem Architectuur, Domain Driven Design, Event Sourcing, Rust, Go, Golang, Python, PHP, Laravel, TypeScript, Vue.js, Kubernetes, Terraform, GitOps, CI/CD",
		"StructuredData":  jsonLd,
	})
}

// func blog(c fiber.Ctx) error {
// 	return web.Render(c, "blog", fiber.Map{"Title": "Mijn Blog"})
// }

func workstationSetup(c fiber.Ctx) error {
	// c.Set(fiber.HeaderStrictTransportSecurity, "max-age=31536000; includeSubDomains")
	return c.Redirect().Status(fiber.StatusFound).To("https://raw.githubusercontent.com/robmeijerink/workstation-setup/main/workstation-setup.sh")
}

func sitemap(c fiber.Ctx) error {
	host := c.Hostname()
	now := time.Now().Format("2006-01-02")

	pages := []struct {
		loc      string
		priority string
	}{
		{loc: "/", priority: "1.0"},
		{loc: "/expertise", priority: "0.8"},
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?>`
	xml += `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`

	for _, page := range pages {
		xml += fmt.Sprintf(`
	<url>
		<loc>https://%s%s</loc>
		<lastmod>%s</lastmod>
		<changefreq>monthly</changefreq>
		<priority>%s</priority>
	</url>`, host, page.loc, now, page.priority)
	}

	xml += `</urlset>`

	c.Type("xml")
	return c.SendString(xml)
}
