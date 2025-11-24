package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	bm "github.com/charmbracelet/wish/bubbletea"
)

const (
	stateMenu = iota
	stateAboutFocus
	stateExperienceFocus
	stateProjectsFocus
)

// Project struct
type Project struct {
	Title       string
	Description string
	Tech        string
}

// Styles
type Styles struct {
	Title    lipgloss.Style
	Desc     lipgloss.Style
	Tech     lipgloss.Style
	Link     lipgloss.Style
	Selected lipgloss.Style
	Help     lipgloss.Style
	Border   lipgloss.Style
	Welcome  lipgloss.Style
	List     lipgloss.Style
	Footer   lipgloss.Style
}

// Experience struct
type Experience struct {
	Position     string
	Company      string
	Period       string
	Description  []string
	Technologies []string
}

// Model
type model struct {
	name        string
	bio         string
	location    string
	email       string
	github      []string
	linkedin    string
	website     string
	projects    []Project
	experiences []Experience
	state       int
	styles      Styles
	selectedNav int // 0: About, 1: Experience, 2: Projects
	cursor      int // for navigating within focused sections
}

func initialModel(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	projects := []Project{
		{
			Title:       "OP_Invoicer",
			Description: "Full-stack invoice generation tool with PDF export, user auth, and dynamic templates.",
			Tech:        "Next.js, Node.js, Firebase, PDF.js, TailwindCSS",
		},
		{
			Title:       "autoAlive",
			Description: "WebRTC-based monitoring and attendance platform for BigBlueButton with real-time metrics.",
			Tech:        "React, Node.js, WebSockets, WebRTC, D3.js",
			// Link:        "github.com/piyushdps/autoAlive",
		},
		{
			Title:       "Acharya Connect",
			Description: "LinkedIn-style MERN stack web app for tech professionals with voice navigation.",
			Tech:        "MongoDB, Express.js, React, Node.js",
			// Link:        "github.com/piyushdps",
		},
		{
			Title:       "Habba21",
			Description: "Event management platform for college fest with volunteer registration and PDF generation.",
			Tech:        "Next.js, Express.js, MongoDB, Bootstrap, JWT",
			// Link:        "github.com/piyushdps/Habba21-apl-and-volunteer",
		},
		{
			Title:       "Terminal SSH Portfolio",
			Description: "This interactive SSH-based portfolio you're using right now!",
			Tech:        "Go, Bubble Tea, Wish, Lipgloss",
			// Link:        "github.com/piyusharyan/terminal-portfolio",
		},
	}

	experiences := []Experience{
		{
			Position: "Software Development Engineer - 2",
			Company:  "imagekit.io",
			Period:   "Aug 2025 – Present",
			Description: []string{
				"Transforming images & videos programmatically",
				"Simplifying and elevating how teams manage, process, and deliver media",
				"Developing aDigital Asset Management (DAM) platform ",
			},
			Technologies: []string{"React", "Rust", "Node", "Zustand", "TypeScript", "Go", "Javascript"},
		},
		{
			Position: "Software Development Engineer - 2",
			Company:  "smallcase Technologies Pvt Ltd",
			Period:   "Oct 2024 – Aug 2025",
			Description: []string{
				"Owner of multiple frontend repositories in Gateway team",
				"Led US Equity transaction onboarding with digilocker KYC integration",
				"Developed loan opt-in flow for Mutual Funds using Next.js & Zustand",
				"Worked on Gin Gonic (Go) for backend feature additions",
				"Enhanced Gateway SDK and CI processes",
			},
			Technologies: []string{"Preact", "Next.js", "React", "Zustand", "TypeScript", "Go", "Gin Gonic"},
		},
		{
			Position: "Software Development Engineer - 1",
			Company:  "smallcase Technologies Pvt Ltd",
			Period:   "Aug 2022 – Sep 2024",
			Description: []string{
				"Improved company CI workflow and internal SDKs",
				"Developed onboarding flows for mutual fund holdings",
				"Built foundational understanding of fintech infrastructure",
				"Worked across frontend libraries and backend services",
			},
			Technologies: []string{"Next.js", "React", "TypeScript", "Go", "Node.js", "Express.js"},
		},
	}

	styles := Styles{
		Title:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).MarginBottom(1),
		Desc:     lipgloss.NewStyle().Foreground(lipgloss.Color("219")).MarginBottom(1),
		Tech:     lipgloss.NewStyle().Foreground(lipgloss.Color("213")).Italic(true).MarginBottom(1),
		Link:     lipgloss.NewStyle().Foreground(lipgloss.Color("87")).Underline(true),
		Selected: lipgloss.NewStyle().Background(lipgloss.Color("57")).Foreground(lipgloss.Color("230")).Bold(true),
		Help:     lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true),
		Border:   lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("170")).Padding(1, 2),
		Welcome:  lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Align(lipgloss.Center).Margin(2, 0),
		List:     lipgloss.NewStyle().Foreground(lipgloss.Color("230")).Margin(1, 0),
		Footer:   lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Align(lipgloss.Center).MarginTop(1),
	}

	m := &model{
		name:        "Piyush Aryan",
		bio:         "SDE-2 @ imagekit.io | Full Stack Developer\n\nBuilding scalable products with expertise in MERN stack and Go.\n3+ years of experience delivering production-grade systems in regulated environments.",
		location:    "Bengaluru, India",
		email:       "piyusharyanofficial@gmail.com",
		github:      []string{"github.com/piyushdps", "github.com/piyushryn"},
		linkedin:    "linkedin.com/in/aryanpiyush",
		website:     "piyusharyan.xyz",
		projects:    projects,
		experiences: experiences,
		state:       stateMenu,
		styles:      styles,
		selectedNav: 0,
		cursor:      0,
	}

	return m, []tea.ProgramOption{tea.WithAltScreen()}
}

func (m *model) Init() tea.Cmd {
	return nil
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case stateMenu:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "up", "k":
				if m.selectedNav > 0 {
					m.selectedNav--
					m.cursor = 0
				}
			case "down", "j":
				if m.selectedNav < 2 {
					m.selectedNav++
					m.cursor = 0
				}
			case "enter":
				switch m.selectedNav {
				case 0:
					m.state = stateAboutFocus
				case 1:
					m.state = stateExperienceFocus
				case 2:
					m.state = stateProjectsFocus
				}
				m.cursor = 0
			}

		case stateAboutFocus, stateExperienceFocus, stateProjectsFocus:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "esc", "b":
				m.state = stateMenu
				m.cursor = 0
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				maxCursor := 0
				if m.state == stateExperienceFocus {
					maxCursor = len(m.experiences) - 1
				} else if m.state == stateProjectsFocus {
					maxCursor = len(m.projects) - 1
				}
				if m.cursor < maxCursor {
					m.cursor++
				}
			}
		}
	}
	return m, nil
}

func (m *model) View() string {
	// Create sidebar
	sidebar := m.renderSidebar()

	// Create content area
	content := m.renderContent()

	// Combine sidebar and content
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, content)
}

func (m *model) renderSidebar() string {
	sidebarStyle := lipgloss.NewStyle().
		Width(25).
		Height(30).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("170")).
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(2)

	normalStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252")).
		Padding(0, 1)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("230")).
		Background(lipgloss.Color("57")).
		Bold(true).
		Padding(0, 1)

	var items []string
	items = append(items, titleStyle.Render(m.name))
	items = append(items, "")

	navItems := []string{"📋 About Me", "💼 Experience", "🚀 Projects"}
	for i, item := range navItems {
		if i == m.selectedNav && m.state == stateMenu {
			items = append(items, selectedStyle.Render("▶ "+item))
		} else {
			items = append(items, normalStyle.Render("  "+item))
		}
	}

	items = append(items, "")
	items = append(items, "")
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Italic(true)

	if m.state == stateMenu {
		items = append(items, helpStyle.Render("↑/↓: Navigate"))
		items = append(items, helpStyle.Render("Enter: Select"))
	} else {
		items = append(items, helpStyle.Render("esc: Back"))
		items = append(items, helpStyle.Render("↑/↓: Scroll"))
	}
	items = append(items, helpStyle.Render("q: Quit"))

	return sidebarStyle.Render(lipgloss.JoinVertical(lipgloss.Left, items...))
}

func (m *model) renderContent() string {
	contentStyle := lipgloss.NewStyle().
		Width(80).
		Height(30).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("170")).
		Padding(1, 2)

	var content string
	switch m.state {
	case stateMenu:
		switch m.selectedNav {
		case 0:
			content = m.renderAboutPreview()
		case 1:
			content = m.renderExperiencePreview()
		case 2:
			content = m.renderProjectsPreview()
		}
	case stateAboutFocus:
		content = m.renderAboutFull()
	case stateExperienceFocus:
		content = m.renderExperienceFull()
	case stateProjectsFocus:
		content = m.renderProjectsFull()
	}

	return contentStyle.Render(content)
}

func (m *model) renderAboutPreview() string {
	title := m.styles.Title.Render("About Me")
	bio := m.styles.Desc.Render(m.bio)
	hint := m.styles.Help.Render("\nPress Enter to view full details →")
	return title + "\n\n" + bio + "\n" + hint
}

func (m *model) renderAboutFull() string {
	var content []string
	content = append(content, m.styles.Title.Render("About Me"))
	content = append(content, "")
	content = append(content, m.styles.Desc.Render(m.bio))
	content = append(content, "")
	content = append(content, m.styles.Tech.Render("📍 Location: ")+m.location)
	content = append(content, m.styles.Tech.Render("📧 Email: ")+m.email)
	content = append(content, m.styles.Tech.Render("🌐 Website: ")+m.website)
	content = append(content, m.styles.Tech.Render("💼 LinkedIn: ")+m.linkedin)
	content = append(content, "")
	content = append(content, m.styles.Tech.Render("GitHub Accounts:"))
	for _, gh := range m.github {
		content = append(content, "  • "+m.styles.Link.Render(gh))
	}
	content = append(content, "")
	content = append(content, m.styles.Tech.Render("Tech Stack:"))
	content = append(content, m.styles.Desc.Render("Frontend: React, Next.js, Preact, TypeScript, Zustand, Redux"))
	content = append(content, m.styles.Desc.Render("Backend: Node.js, Go (Gin Gonic),Rust ,Express.js"))
	content = append(content, m.styles.Desc.Render("Database: MongoDB, SQL"))
	content = append(content, m.styles.Desc.Render("Tools: Git, Docker, CI/CD, Webpack, Vite, Sharp, NeonRs"))

	return lipgloss.JoinVertical(lipgloss.Left, content...)
}

func (m *model) renderExperiencePreview() string {
	title := m.styles.Title.Render("Experience")
	preview := m.styles.Desc.Render(fmt.Sprintf("Total Roles: %d\n\nCurrent: %s @ %s",
		len(m.experiences),
		m.experiences[0].Position,
		m.experiences[0].Company))
	hint := m.styles.Help.Render("\nPress Enter to explore details →")
	return title + "\n\n" + preview + "\n" + hint
}

func (m *model) renderExperienceFull() string {
	var content []string
	content = append(content, m.styles.Title.Render("Work Experience"))
	content = append(content, "")

	for i, exp := range m.experiences {
		cursor := "  "
		if i == m.cursor {
			cursor = "▶ "
		}

		role := cursor + m.styles.Selected.Render(exp.Position)
		company := m.styles.Tech.Render(exp.Company + " • " + exp.Period)

		content = append(content, role)
		content = append(content, company)

		if i == m.cursor {
			content = append(content, "")
			for _, desc := range exp.Description {
				content = append(content, m.styles.Desc.Render("  • "+desc))
			}
			content = append(content, "")
			techLine := "  Tech: " + lipgloss.JoinHorizontal(lipgloss.Left, exp.Technologies...)
			content = append(content, m.styles.Link.Render(techLine))
		}

		content = append(content, "")
	}

	return lipgloss.JoinVertical(lipgloss.Left, content...)
}

func (m *model) renderProjectsPreview() string {
	title := m.styles.Title.Render("Projects")
	preview := m.styles.Desc.Render(fmt.Sprintf("Total Projects: %d\n\nFeatured: %s",
		len(m.projects),
		m.projects[0].Title))
	hint := m.styles.Help.Render("\nPress Enter to browse projects →")
	return title + "\n\n" + preview + "\n" + hint
}

func (m *model) renderProjectsFull() string {
	var content []string
	content = append(content, m.styles.Title.Render("Projects"))
	content = append(content, "")

	for i, proj := range m.projects {
		cursor := "  "
		if i == m.cursor {
			cursor = "▶ "
		}

		title := cursor + m.styles.Selected.Render(proj.Title)
		content = append(content, title)

		if i == m.cursor {
			content = append(content, m.styles.Desc.Render("  "+proj.Description))
			content = append(content, m.styles.Tech.Render("  Tech: "+proj.Tech))
			// content = append(content, m.styles.Link.Render("  🔗 "+proj.Link))
		}

		content = append(content, "")
	}

	return lipgloss.JoinVertical(lipgloss.Left, content...)
}

func main() {
	server, err := wish.NewServer(
		wish.WithAddress(":2222"),
		wish.WithMiddleware(
			bm.Middleware(func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
				m, opts := initialModel(s)
				return m, opts
			}),
		),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to start server:", err)
		os.Exit(1)
	}
	fmt.Println("SSH Portfolio running on port 2222. Connect via: ssh localhost -p 2222")
	if err := server.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "Server error:", err)
		os.Exit(1)
	}
}
