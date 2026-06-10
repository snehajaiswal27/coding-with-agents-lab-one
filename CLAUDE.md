# CLAUDE.md

This file guides Claude Code when working with code in this repository.

## Project Overview

**This repository is a teaching lab** for AI-assisted development workflows (spec-driven development and vibe coding). ShelfLife — a book catalog app — is the codebase students work on. The lab includes exercise tickets (SL-142, SL-155) in `jira-issues/` for hands-on practice; see `README.md` for the full lab curriculum.

ShelfLife is a book catalog app that lets users browse, add, and review books through a lightweight Go + TypeScript web interface.

## Architecture

- **Backend:** Go standard library (`net/http`, Go 1.22+ routing). No external dependencies.
- **Frontend:** TypeScript compiled via esbuild. Vanilla DOM manipulation, no framework.
- **Data:** `backend/data.json` loaded into memory at startup, written to disk on mutations. No database.

## File Structure

```
backend/
  main.go          HTTP server, API routes, static file serving
  data.go          JSON file read/write, in-memory store, helper functions
  data_test.go     Unit tests for helper logic
  data.json        Book + review data (the "database")
  go.mod           Go module definition
frontend/
  src/app.ts       Frontend: fetch calls, DOM manipulation, typed interfaces
  public/          Static files served by Go backend
    index.html     Book catalog page
    book.html      Book detail + reviews page
    stats.html     Stats dashboard page
    style.css      All styles
    app.js         Compiled output (gitignored)
  package.json     Dev deps (esbuild, typescript)
  tsconfig.json    TypeScript config
jira-issues/
  SL-142.md        Ticket: search, filtering & pagination
  SL-155.md        Ticket: "New" badge on book cards
```

## Build & Run

```bash
make setup    # first time: installs/upgrades Go and Node via brew
make start    # build frontend + start server on :8888
make build    # rebuild frontend only (after TypeScript changes)
```

## API Endpoints

- `GET /api/books` -- list all books (returns JSON array)
- `POST /api/books` -- create book (JSON body: title, author, genre, cover_url)
- `GET /api/books/{id}` -- single book with reviews
- `POST /api/books/{id}/reviews` -- add review (JSON body: rating 1-5, text)
- `GET /api/stats` -- stats with total_books, total_reviews, average_rating, genre_breakdown

## Conventions

- All JSON uses `snake_case` field names
- Timestamps are RFC 3339 format
- Data resets: `git checkout backend/data.json`

## Context Files

- `CLAUDE.md` -- Team-shared project context. Checked into git. Describes architecture, conventions, and build commands for all contributors (human and AI).
- `CLAUDE.local.md` -- Personal context. Gitignored. Created per-developer for individual notes, exploration summaries, or local environment details. Claude Code reads both files automatically.
