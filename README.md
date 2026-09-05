# SSHFolio

A customizable, modular Text User Interface (TUI) portfolio built by me.
Powered by the Bubble Tea framework, this application allows you to showcase your projects, biography, and skills directly in the terminal via a self-hosted SSH server or local binary.

## Features

- **Terminal Native**: A fully functional, mouse-supported TUI that runs completely in the terminal.
- **SSH Accessible**: Configured to run as an SSH server for easy public access (`ssh your-domain.com -p 23234`).
- **Markdown Driven**: Customize pages and project entries simply by writing standard Markdown. 
- **Dockerized Deployment**: Deploy anywhere easily with the included Docker configurations.

## Quick Start

### Installation

1. **Clone the Repository**
   ```bash
   git clone https://github.com/Sreejesh06/sshfolio.git
   cd sshfolio
   ```

2. **Configuration**
   Copy the environment template and customize your settings:
   ```bash
   cp .env.sample .env
   ```
   Edit `.env` to configure your SSH port, header text, and project links.

3. **Deploy**
   Build and run the background service using Docker Compose:
   ```bash
   docker-compose up -d --build
   ```

4. **Connect**
   SSH into your new portfolio to verify it works:
   ```bash
   ssh localhost -p 23234
   ```

## Customization

All portfolio content is dynamically loaded from the `/assets/markdown/` directory.
- Edit `homepage.md`, `about.md`, and `contact.md` to update the core navigation pages.
- Add or modify markdown files in `/assets/markdown/projects/` to manage your portfolio entries.
- Adjust `ui/styles.go` to override base theme colors (ANSI 256 true color compatible).

## License

This project is licensed under the MIT License. See the LICENSE file for details.
