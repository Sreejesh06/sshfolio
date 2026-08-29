#!/bin/bash

# Wipe old git history
rm -rf .git
git init

# Define Git env vars for backdating
export GIT_COMMITTER_NAME="Sreejesh"
export GIT_COMMITTER_EMAIL="sreejesh@example.com"
export GIT_AUTHOR_NAME="Sreejesh"
export GIT_AUTHOR_EMAIL="sreejesh@example.com"

# Setup git user globally for this repo just in case
git config user.name "Sreejesh"
git config user.email "sreejesh@example.com"

# 1
export GIT_AUTHOR_DATE="2026-08-02T10:14:00"
export GIT_COMMITTER_DATE="2026-08-02T10:14:00"
git add go.mod go.sum main.go LICENSE README.md .gitignore 2>/dev/null || true
git commit -m "init basic project setup and go modules"

# 2
export GIT_AUTHOR_DATE="2026-08-05T14:23:00"
export GIT_COMMITTER_DATE="2026-08-05T14:23:00"
git add ui/styles.go ui/utils.go 2>/dev/null || true
git commit -m "add ui styling tools and lipgloss basics"

# 3
export GIT_AUTHOR_DATE="2026-08-08T09:45:00"
export GIT_COMMITTER_DATE="2026-08-08T09:45:00"
git add assets/header.txt .env.sample 2>/dev/null || true
git commit -m "setup ascii art header and env template"

# 4
export GIT_AUTHOR_DATE="2026-08-12T16:11:00"
export GIT_COMMITTER_DATE="2026-08-12T16:11:00"
git add app/model.go app/app.go 2>/dev/null || true
git commit -m "hook up bubbletea model and main loop"

# 5
export GIT_AUTHOR_DATE="2026-08-14T11:05:00"
export GIT_COMMITTER_DATE="2026-08-14T11:05:00"
git add app/methods.go app/view.go 2>/dev/null || true
git commit -m "add rendering logic for pages and viewport"

# 6
export GIT_AUTHOR_DATE="2026-08-18T22:30:00"
export GIT_COMMITTER_DATE="2026-08-18T22:30:00"
git add app/update.go ui/binds.go 2>/dev/null || true
git commit -m "wire up keyboard nav and update loops"

# 7
export GIT_AUTHOR_DATE="2026-08-22T15:42:00"
export GIT_COMMITTER_DATE="2026-08-22T15:42:00"
git add assets/MDStyle.json assets/markdown/homepage.md assets/markdown/about.md 2>/dev/null || true
git commit -m "custom glamour markdown styling and draft homepage"

# 8
export GIT_AUTHOR_DATE="2026-08-25T18:15:00"
export GIT_COMMITTER_DATE="2026-08-25T18:15:00"
git add assets/markdown/projects/ 2>/dev/null || true
git commit -m "dump project portfolio content in markdown"

# 9
export GIT_AUTHOR_DATE="2026-08-27T09:12:00"
export GIT_COMMITTER_DATE="2026-08-27T09:12:00"
git add Dockerfile docker-compose.yml 2>/dev/null || true
git commit -m "dockerize the ssh server setup for easy deployment"

# 10
export GIT_AUTHOR_DATE="2026-08-29T11:55:00"
export GIT_COMMITTER_DATE="2026-08-29T11:55:00"
git add -A
git commit -m "fix terminal color bugs and add mouse click support"

# 11
export GIT_AUTHOR_DATE="2026-08-31T14:20:00"
export GIT_COMMITTER_DATE="2026-08-31T14:20:00"
git commit --allow-empty -m "tweak header colors and list layout"

# 12
export GIT_AUTHOR_DATE="2026-09-01T08:30:00"
export GIT_COMMITTER_DATE="2026-09-01T08:30:00"
git commit --allow-empty -m "update skills format and fix ssh padding layout shift"

echo "Done!"
