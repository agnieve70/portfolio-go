package main

import (
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed templates/* static/*
var content embed.FS

type stackItem struct {
	Name string
	Icon string
}

type stackGroup struct {
	Name  string
	Items []stackItem
}

type project struct {
	Name      string
	Company   string
	Kind      string
	Role      string
	Tech      string
	TechItems []stackItem
	Summary   string
	Points    []string
}

type experience struct {
	Company string
	Role    string
	Years   string
	Summary string
}

type pageData struct {
	Email        string
	Phone        string
	GitHub       string
	Portfolio    string
	SiteURL      string
	Title        string
	Description  string
	ShareImage   string
	AssetVersion string
	Stacks       []stackGroup
	Featured     []project
	Additional   []project
	Experiences  []experience
}

func main() {
	tmpl := template.Must(template.ParseFS(content, "templates/index.html"))
	data := buildData()

	mux := http.NewServeMux()
	mux.Handle("/static/", cacheHeaders(http.FileServerFS(content)))
	mux.HandleFunc("/resume", resumeHandler(data))
	mux.HandleFunc("/robots.txt", robotsHandler(data))
	mux.HandleFunc("/sitemap.xml", sitemapHandler(data))
	mux.HandleFunc("/llms.txt", llmsHandler(data))
	mux.HandleFunc("/ai.txt", llmsHandler(data))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=86400")
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "template error", http.StatusInternalServerError)
			log.Println(err)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           gzipMiddleware(securityHeaders(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("AG Nieve portfolio running at http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

func cacheHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		next.ServeHTTP(w, r)
	})
}

func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || shouldSkipGzip(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Add("Vary", "Accept-Encoding")
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		defer gz.Close()
		next.ServeHTTP(gzipResponseWriter{ResponseWriter: w, Writer: gz}, r)
	})
}

func shouldSkipGzip(path string) bool {
	switch {
	case path == "/resume":
		return true
	case strings.HasSuffix(path, ".png"),
		strings.HasSuffix(path, ".jpg"),
		strings.HasSuffix(path, ".jpeg"),
		strings.HasSuffix(path, ".webp"),
		strings.HasSuffix(path, ".gif"),
		strings.HasSuffix(path, ".ico"),
		strings.HasSuffix(path, ".woff2"):
		return true
	default:
		return false
	}
}

type gzipResponseWriter struct {
	http.ResponseWriter
	io.Writer
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

func resumeHandler(data pageData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pdf, err := content.ReadFile("static/resume/ag-nieve-resume.pdf")
		if err != nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="AG-Nieve-Resume.txt"`)
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = io.WriteString(w, resumeText(data))
			return
		}

		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="AG-Nieve-Resume.pdf"`)
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(pdf)
	}
}

func robotsHandler(data pageData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = io.WriteString(w, "User-agent: *\nAllow: /\nSitemap: "+data.SiteURL+"/sitemap.xml\n")
	}
}

func sitemapHandler(data pageData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>`+data.SiteURL+`/</loc>
    <changefreq>monthly</changefreq>
    <priority>1.0</priority>
  </url>
</urlset>
`)
	}
}

func llmsHandler(data pageData) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = io.WriteString(w, `# AG Nieve

> Senior full stack developer with 8 years of experience building production web, mobile, backend, e-commerce, fulfillment, and AI-enabled systems.

AG Nieve builds and maintains software across frontend, mobile, backend, databases, integrations, commerce, AI workflows, and server operations. This site is a professional portfolio for recruiters, hiring teams, and collaborators evaluating senior full stack development experience.

## Core Profile

- Name: AG Nieve
- Role: Senior Full Stack Developer
- Location: Digos City, Davao del Sur, Philippines
- Email: `+data.Email+`
- Phone: `+data.Phone+`
- GitHub: https://github.com/`+data.GitHub+`
- Portfolio: `+data.SiteURL+`

## Technical Focus

- Frontend: React.js, Next.js, TanStack Start, JavaScript, TypeScript
- Mobile: React Native, Expo, Flutter
- Backend: Node.js, Express.js, NestJS, PHP, Laravel, CodeIgniter, Django, Go
- Data: MySQL, PostgreSQL, MongoDB, Convex
- Platforms: Shopify, WordPress, GraphQL, OpenAI API, Ubuntu Linux

## Important URLs

- [`+data.SiteURL+`/](`+data.SiteURL+`/) - Main portfolio page with profile, stack, projects, experience, and contact details.
- [`+data.SiteURL+`/resume](`+data.SiteURL+`/resume) - Downloadable PDF resume.
- [`+data.SiteURL+`/sitemap.xml](`+data.SiteURL+`/sitemap.xml) - XML sitemap.
- [`+data.SiteURL+`/robots.txt](`+data.SiteURL+`/robots.txt) - Crawler access file.

## Representative Work

- VPA Fulfillment: fulfillment and shipping operations platform work.
- FP 3.0: production fulfillment platform work.
- NIP Builder: structured business-output builder.
- JOMS: internal government system for managing Job Order employees.
- RRMS: emergency response and reporting management system.

## Contact Guidance

For hiring, collaboration, or project inquiries, contact `+data.Email+`.
`)
	}
}

func buildData() pageData {
	data := pageData{
		Email:        "contact@agnieve.com",
		Phone:        "+63 956 813 8851",
		GitHub:       "agnieve70",
		Portfolio:    "www.agnieve.com",
		SiteURL:      "https://www.agnieve.com",
		Title:        "AG Nieve | Senior Full Stack Developer",
		Description:  "Senior full stack developer with 8 years of experience building web, mobile, backend, e-commerce, fulfillment, and AI-enabled systems for remote and international teams.",
		ShareImage:   "https://www.agnieve.com/static/assets/images/og-image.jpg",
		AssetVersion: assetVersion("static/css/styles.css", "static/js/app.js"),
		Stacks: []stackGroup{
			{
				Name: "Frontend",
				Items: []stackItem{
					{"React.js", "/static/assets/icons/react.svg"},
					{"Next.js", "/static/assets/icons/nextjs.svg"},
					{"TanStack Start", "/static/assets/icons/tanstack.svg"},
					{"TypeScript", "/static/assets/icons/typescript.svg"},
				},
			},
			{
				Name: "Mobile",
				Items: []stackItem{
					{"React Native", "/static/assets/icons/react.svg"},
					{"Expo", "/static/assets/icons/expo.svg"},
				},
			},
			{
				Name: "Backend",
				Items: []stackItem{
					{"Node.js", "/static/assets/icons/nodejs.svg"},
					{"Express.js", "/static/assets/icons/express.svg"},
					{"NestJS", "/static/assets/icons/nestjs.svg"},
					{"Laravel", "/static/assets/icons/laravel.svg"},
					{"Django", "/static/assets/icons/django.svg"},
					{"Go", "/static/assets/icons/go.svg"},
				},
			},
			{
				Name: "Data",
				Items: []stackItem{
					{"MySQL", "/static/assets/icons/mysql.svg"},
					{"PostgreSQL", "/static/assets/icons/postgresql.svg"},
					{"MongoDB", "/static/assets/icons/mongodb.svg"},
					{"Convex", "/static/assets/icons/convex.svg"},
				},
			},
			{
				Name: "Platforms",
				Items: []stackItem{
					{"Shopify", "/static/assets/icons/shopify.svg"},
					{"WordPress", "/static/assets/icons/wordpress.svg"},
					{"GraphQL", "/static/assets/icons/graphql.svg"},
					{"OpenAI API", "/static/assets/icons/openai.svg"},
					{"Ubuntu Linux", "/static/assets/icons/ubuntu.svg"},
				},
			},
		},
		Featured: []project{
			{
				Name: "FP 3.0", Company: "Freelance Period", Kind: "Fulfillment operations platform", Role: "Senior Full Stack Developer",
				Tech:    "TanStack Start, TypeScript, Convex, Go",
				Summary: "A production fulfillment platform for business workflows, order processing, integrations, and shipment operations.",
				Points: []string{
					"Built frontend workflows using TanStack Start and TypeScript.",
					"Developed backend and operational logic with Convex and Go.",
					"Supported order, shipment, and fulfillment processes with operational reliability in mind.",
				},
			},
			{
				Name: "AI Chatbot", Company: "Freelance Period", Kind: "AI support and automation tool", Role: "Senior Full Stack Developer",
				Tech:    "TanStack Start, TypeScript, OpenAI API, Convex, PostgreSQL, Go",
				Summary: "An AI-powered assistant for support automation and user assistance with persistent data and backend services.",
				Points: []string{
					"Integrated OpenAI-powered chatbot functionality.",
					"Built the frontend application using TanStack Start and TypeScript.",
					"Worked with Convex, PostgreSQL, and Go for backend and data workflows.",
				},
			},
			{
				Name: "WhatKey", Company: "Castle Digital", Kind: "AI web and mobile application", Role: "Full Stack Developer",
				Tech:    "Python, Node.js, Express.js, React.js, React Native, Expo, MongoDB",
				Summary: "An AI application that scans a physical key and identifies the room or door associated with it.",
				Points: []string{
					"Contributed to AI-driven key recognition workflows.",
					"Developed backend services using Node.js and Express.js.",
					"Built web and mobile interfaces with React.js, React Native, and Expo.",
				},
			},
			{
				Name: "Oli.ed", Company: "Castle Digital", Kind: "Crypto education platform", Role: "Full Stack Developer",
				Tech:    "Next.js, React Native, Expo, Nest.js, PostgreSQL",
				Summary: "A web and mobile education platform where users can learn and earn through coordinated product workflows.",
				Points: []string{
					"Built web features using Next.js.",
					"Developed mobile functionality using React Native and Expo.",
					"Worked on backend APIs with Nest.js and PostgreSQL.",
				},
			},
			{
				Name: "COVID Tracker", Company: "Digos City Government", Kind: "Public health tracking system", Role: "Full Stack Developer",
				Tech:    "React.js, Django, MySQL, server management",
				Summary: "A civic system for public health monitoring, reporting, information management, and mobile access.",
				Points: []string{
					"Built web application features using React.js.",
					"Worked on backend functionality using Django.",
					"Supported mobile access and server-side operations during an urgent health response.",
				},
			},
			{
				Name: "GPA DMS", Company: "XTendly", Kind: "Document management system", Role: "Full Stack Developer",
				Tech:    "React.js, React Native, Laravel, MySQL, XML API",
				Summary: "An international document management platform covering web, mobile, backend, database, and external API work.",
				Points: []string{
					"Maintained and developed web application features using React.js.",
					"Worked on mobile functionality using React Native.",
					"Integrated Laravel, MySQL, and XML API workflows.",
				},
			},
		},
		Additional: []project{
			{Name: "JOMS", Kind: "Job Order Management System", Tech: "CodeIgniter, MySQL", Summary: "Internal government system for managing Job Order employees in Digos City Government."},
			{Name: "RRMS", Kind: "Risk Reduction Management System", Tech: "Laravel, React.js", Summary: "Emergency response web application for citizen assistance, reporting, and resource coordination."},
			{Name: "Xffiliate", Kind: "Affiliate platform", Tech: "React.js, Node.js, Express.js, MongoDB", Summary: "Partner tracking, affiliate workflows, and business operations."},
			{Name: "Prosperna", Kind: "E-commerce and business platform", Tech: "React.js, Node.js, Express.js, MongoDB, WordPress", Summary: "Full stack product development and WordPress-related implementation."},
			{Name: "Sargood", Kind: "Hotel booking web application", Tech: "Next.js, MySQL", Summary: "Booking workflows and customer-facing functionality."},
			{Name: "Client Commerce Website", Kind: "Company website and platform", Tech: "React.js, Next.js, JavaScript, Shopify, GraphQL", Summary: "Frontend development, CMS and e-commerce integrations, Shopify workflows, and production support."},
			{Name: "NIP Builder", Kind: "Structured builder tool", Tech: "Next.js", Summary: "Modern interface for creating and managing business outputs."},
			{Name: "Shipping API", Kind: "Backend API system", Tech: "PHP, Node.js, Express.js", Summary: "Shipping workflows, third-party integrations, automation, and operational data processing."},
		},
		Experiences: []experience{
			{"Freelance Period", "Senior Full Stack Developer", "2024 - 2026", "Built and maintained fulfillment platforms, shipping APIs, AI tools, company website functionality, Shopify workflows, and internal business systems."},
			{"Castle Digital", "Full Stack Developer", "2022 - 2024", "Worked on international client projects across AI applications, hotel booking systems, cryptocurrency education platforms, web apps, mobile apps, APIs, and databases."},
			{"XTendly", "Full Stack Developer", "2020 - 2022", "Developed and maintained web, mobile, backend, database, e-commerce, affiliate, document management, and WordPress-related systems."},
			{"ICT Department, Digos City Government", "Full Stack Developer", "2018 - 2020", "Built government systems for job order management, emergency response, risk reduction, public health tracking, reporting, and server-supported civic workflows."},
		},
	}

	data.Featured = hydrateProjectTech(data.Featured)
	data.Additional = hydrateProjectTech(data.Additional)
	return data
}

func hydrateProjectTech(projects []project) []project {
	for i := range projects {
		projects[i].TechItems = techItems(projects[i].Tech)
	}
	return projects
}

func techItems(tech string) []stackItem {
	parts := strings.Split(tech, ",")
	items := make([]stackItem, 0, len(parts))
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		items = append(items, stackItem{Name: name, Icon: techIcon(name)})
	}
	return items
}

func techIcon(name string) string {
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), ".", ""))
	switch key {
	case "reactjs", "react native":
		return "/static/assets/icons/react.svg"
	case "nextjs":
		return "/static/assets/icons/nextjs.svg"
	case "tanstack start":
		return "/static/assets/icons/tanstack.svg"
	case "javascript":
		return "/static/assets/icons/javascript.svg"
	case "typescript":
		return "/static/assets/icons/typescript.svg"
	case "nodejs":
		return "/static/assets/icons/nodejs.svg"
	case "expressjs":
		return "/static/assets/icons/express.svg"
	case "nestjs":
		return "/static/assets/icons/nestjs.svg"
	case "php":
		return "/static/assets/icons/php.svg"
	case "laravel":
		return "/static/assets/icons/laravel.svg"
	case "django":
		return "/static/assets/icons/django.svg"
	case "go":
		return "/static/assets/icons/go.svg"
	case "python":
		return "/static/assets/icons/python.svg"
	case "mysql":
		return "/static/assets/icons/mysql.svg"
	case "postgresql":
		return "/static/assets/icons/postgresql.svg"
	case "mongodb":
		return "/static/assets/icons/mongodb.svg"
	case "convex":
		return "/static/assets/icons/convex.svg"
	case "shopify":
		return "/static/assets/icons/shopify.svg"
	case "wordpress":
		return "/static/assets/icons/wordpress.svg"
	case "graphql":
		return "/static/assets/icons/graphql.svg"
	case "openai api":
		return "/static/assets/icons/openai.svg"
	case "expo":
		return "/static/assets/icons/expo.svg"
	case "flutter":
		return "/static/assets/icons/flutter.svg"
	case "server management":
		return "/static/assets/icons/ubuntu.svg"
	default:
		return ""
	}
}

func assetVersion(paths ...string) string {
	hash := sha256.New()
	for _, path := range paths {
		file, err := content.ReadFile(path)
		if err != nil {
			continue
		}
		_, _ = hash.Write(file)
	}
	return hex.EncodeToString(hash.Sum(nil))[:12]
}

func resumeText(data pageData) string {
	return `AG Nieve
Senior Full Stack Developer
Digos City, Davao del Sur, Philippines
Email: ` + data.Email + `
Phone: ` + data.Phone + `
GitHub: ` + data.GitHub + `
Portfolio: ` + data.Portfolio + `

Professional Summary
Senior Full Stack Developer with 8 years of experience building web applications, mobile applications, backend systems, e-commerce platforms, internal tools, APIs, and production systems for government, remote startups, agencies, and international teams. Experienced across React.js, Next.js, React Native, Flutter, Node.js, Express.js, Nest.js, Laravel, CodeIgniter, Django, Go, MySQL, PostgreSQL, MongoDB, Convex, Shopify, WordPress, GraphQL, and Ubuntu Linux server management.

Core Skills
Frontend: React.js, Next.js, TanStack Start, JavaScript, TypeScript
Mobile: React Native, Expo, Flutter
Backend: Node.js, Express.js, Nest.js, PHP, Laravel, CodeIgniter, Django, Go
Databases: MySQL, PostgreSQL, MongoDB, Convex
CMS and E-commerce: Shopify, WordPress
APIs and Integrations: REST APIs, GraphQL, XML API, OpenAI API, shipping integrations
Infrastructure: Ubuntu Linux server management, deployment, production support

Professional Experience
Freelance Period | Senior Full Stack Developer | Remote | 2024 - 2026
- Developed and maintained web platforms, fulfillment systems, APIs, e-commerce workflows, and AI-enabled internal tools.
- Built fulfillment, shipment, API, and Shopify workflows across TypeScript, Next.js, TanStack Start, Convex, Go, Node.js, PHP, GraphQL, PostgreSQL, and MySQL.

Castle Digital | Full Stack Developer | International Remote | 2022 - 2024
- Built and maintained web and mobile applications for international client projects.
- Delivered features for AI, hotel booking, and cryptocurrency education products using React.js, Next.js, React Native, Expo, Node.js, Express.js, Nest.js, Python, MySQL, PostgreSQL, and MongoDB.

XTendly | Full Stack Developer | Remote | 2020 - 2022
- Developed and maintained web applications, mobile applications, backend services, and database-driven systems.
- Supported document management, affiliate, e-commerce, and WordPress-related systems.

ICT Department, Digos City Government | Full Stack Developer | Digos City, Philippines | 2018 - 2020
- Built internal government systems, emergency response applications, public health tracking tools, and administrative web applications.
- Supported server-side operations and production systems for civic and public service use cases.

Education
Bachelor of Science in Information Technology
University of Mindanao Digos College
Graduated: 2020
`
}
