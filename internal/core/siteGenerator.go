package site

import (
	"bytes"
	"fmt"
	htmltemplate "html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"gopkg.in/yaml.v3"
)

type Generator struct {
	templatesDir string
	outputDir    string
}

func NewGenerator() Generator {
	return Generator{
		templatesDir: filepath.Join("ui", "web", "templates"),
		outputDir:    "dist",
	}
}

func (g Generator) Generate() error {
	posts, err := loadPosts("posts")
	if err != nil {
		return err
	}

	templatePath := filepath.Join(g.templatesDir, "home.html.tmpl")
	tmpl, err := htmltemplate.New(filepath.Base(templatePath)).Funcs(htmltemplate.FuncMap{
		// Only HTML produced by Goldmark is passed here; raw Markdown HTML is disabled.
		"markdownHTML": func(value string) htmltemplate.HTML { return htmltemplate.HTML(value) },
	}).ParseFiles(templatePath)
	if err != nil {
		return fmt.Errorf("parse %q: %w", templatePath, err)
	}

	data := struct {
		Posts []Post
		Post  *Post
	}{Posts: posts}

	for _, page := range []string{"index.html", "archive/index.html"} {
		if err := renderPage(tmpl, filepath.Join(g.outputDir, page), data); err != nil {
			return err
		}
	}

	for i := range posts {
		data.Post = &posts[i]
		outputPath := filepath.Join(g.outputDir, "blog", posts[i].Slug, "index.html")
		if err := renderPage(tmpl, outputPath, data); err != nil {
			return err
		}
	}
	return nil
}

func loadPosts(directory string) ([]Post, error) {
	paths, err := filepath.Glob(filepath.Join(directory, "*.md"))
	if err != nil {
		return nil, fmt.Errorf("find posts: %w", err)
	}
	posts := make([]Post, 0, len(paths))
	markdown := goldmark.New()
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".md")
		if len(name) < 12 || name[10] != '-' {
			return nil, fmt.Errorf("post %q must be named YYYY-MM-DD-slug.md", path)
		}
		if _, err := time.Parse(time.DateOnly, name[:10]); err != nil {
			return nil, fmt.Errorf("post date in %q: %w", path, err)
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", path, err)
		}
		source = bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n"))
		frontMatter, body, found := bytes.Cut(bytes.TrimPrefix(source, []byte("---\n")), []byte("\n---\n"))
		if !bytes.HasPrefix(source, []byte("---\n")) || !found {
			return nil, fmt.Errorf("post %q requires YAML front matter", path)
		}
		var post Post
		if err := yaml.Unmarshal(frontMatter, &post); err != nil {
			return nil, fmt.Errorf("parse front matter in %q: %w", path, err)
		}
		if strings.TrimSpace(post.Title) == "" {
			return nil, fmt.Errorf("post %q requires a title", path)
		}
		post.Date, post.Slug = name[:10], name[11:]
		var rendered bytes.Buffer
		if err := markdown.Convert(body, &rendered); err != nil {
			return nil, fmt.Errorf("render Markdown in %q: %w", path, err)
		}
		post.HTML = rendered.String()
		posts = append(posts, post)
	}
	// ISO dates sort chronologically; ties retain the filename order from Glob.
	sort.SliceStable(posts, func(i, j int) bool { return posts[i].Date > posts[j].Date })
	return posts, nil
}

func renderPage(tmpl *htmltemplate.Template, outputPath string, data any) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return fmt.Errorf("create page directory: %w", err)
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create %q: %w", outputPath, err)
	}
	defer outputFile.Close()

	if err := tmpl.Execute(outputFile, data); err != nil {
		return fmt.Errorf("render %q: %w", outputPath, err)
	}

	return outputFile.Close()
}
