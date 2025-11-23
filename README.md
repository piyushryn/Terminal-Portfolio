# SSH Portfolio - Piyush Aryan

An interactive SSH-based TUI portfolio built with Charm's Wish, Bubble Tea, and Lipgloss.

## 🚀 Features

- **SSH-based Interface**: Connect via SSH for an interactive terminal experience
- **Three-State Navigation**: 
  - Welcome screen with bio
  - Project list with filtering
  - Detailed project view
- **Keyboard Navigation**: 
  - Arrow keys to navigate
  - Enter to select
  - `b` to go back
  - `q` or `Ctrl+C` to quit
  - Type to filter projects
- **Beautiful Styling**: Custom colors and borders using Lipgloss

## 📦 Tech Stack

- **Go** 1.20+
- **Charm Wish** - SSH server framework
- **Charm Bubble Tea** - TUI framework
- **Charm Lipgloss** - Terminal styling
- **Charm Bubbles** - TUI components (list)
- **Charm SSH** - SSH library

## 🛠️ Installation & Running

### Prerequisites
- Go 1.20 or higher

### Build and Run

```bash
# Install dependencies
go mod tidy

# Run the server
go run main.go
```

The server will start on port 2222.

### Connect to Your Portfolio

```bash
ssh localhost -p 2222
```

## 🎨 UI Layout

### Sidebar Navigation (Left)
- **About Me**: Personal info, tech stack, contact details
- **Experience**: Work history with expandable details
- **Projects**: Portfolio projects with descriptions

### Content Area (Right)
- Preview mode when navigating sidebar
- Detailed view when section is focused
- Interactive scrolling for experience and projects

### Keyboard Controls
- `↑/↓` or `j/k`: Navigate
- `Enter`: Focus selected section
- `Esc` or `b`: Back to sidebar
- `q`: Quit

## 📝 Customization

Edit `main.go` to customize:

1. **User Details**: Update `name` and `bio` in `initialModel()`
2. **Projects**: Modify the `projects` slice with your own projects
3. **Styling**: Adjust colors and styles in the `Styles` struct
4. **Port**: Change the port in `wish.WithAddress(":2222")`

## 🌐 Deployment

### Local Development
```bash
go run main.go
```

### Build Binary
```bash
go build -o ssh-portfolio
./ssh-portfolio
```

### Deploy to VPS
For complete deployment instructions to a VPS (DigitalOcean, AWS, Linode, etc.), see **[DEPLOYMENT.md](DEPLOYMENT.md)**

Quick steps:
1. Set up a VPS with Ubuntu/Debian
2. Install Go 1.20+
3. Clone/upload your repository
4. Build binary: `go build -o ssh-portfolio`
5. Set up systemd service
6. Configure firewall (allow port 2222)
7. Connect: `ssh your-vps-ip -p 2222`

**Detailed guide with systemd setup, security best practices, custom domains, and troubleshooting in [DEPLOYMENT.md](DEPLOYMENT.md)**

## 📄 License

MIT

## 👤 Author

**Piyush Aryan**
- Website: [piyusharyan.xyz](https://piyusharyan.xyz)
- GitHub: [@piyushdps](https://github.com/piyushdps) | [@piyushryn](https://github.com/piyushryn)
- LinkedIn: [aryanpiyush](https://linkedin.com/in/aryanpiyush)
- Email: piyusharyanofficial@gmail.com

## 🎯 Features

- ✅ Sidebar navigation with three sections
- ✅ About Me: Full bio, tech stack, contact details
- ✅ Experience: Work history from smallcase Technologies
- ✅ Projects: 5 featured projects with details
- ✅ Responsive keyboard navigation
- ✅ Beautiful styling with Lipgloss
- ✅ Production-ready systemd setup

## 📚 Resources

- [DEPLOYMENT.md](DEPLOYMENT.md) - Complete VPS deployment guide
- [Go Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Charm Wish](https://github.com/charmbracelet/wish) - SSH server framework
