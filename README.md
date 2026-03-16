# Snip

Snip is a tiny, offline‑first CLI snippet manager designed for developers who want a fast, local, and reliable way to store, search, and reuse code snippets. It’s built as a single Go binary with zero external services, a simple SQLite backend, and a clean, contributor‑friendly architecture.

Snip is intentionally minimal — no cloud sync, no accounts, no vendor lock‑in. Just your snippets, stored locally, searchable instantly, and editable in your `$EDITOR`.

---

## ✨ Why Snip?

Developers constantly reuse small pieces of code: shell commands, SQL queries, API calls, config fragments, debugging tricks, and more. But these snippets end up scattered across:

- random files  
- notes apps  
- browser bookmarks  
- chat messages  
- GitHub gists  
- terminal history  

Snip solves this by giving you:

- **One place** for all your snippets  
- **Fast search** from the terminal  
- **Full offline reliability**  
- **Editor‑based editing** (`$EDITOR`)  
- **Optional clipboard copy**  
- **Optional encryption (coming soon)**  
- **A simple codebase anyone can contribute to**

If you live in the terminal, Snip fits naturally into your workflow.

---

## 🚀 Features

- Add snippets from stdin or flags  
- List and search snippets  
- Retrieve snippet bodies  
- Edit metadata or body (including `$EDITOR` support)  
- Export/import JSON  
- Optional clipboard copy (`--clip`)  
- SQLite storage in `~/.snip/snip.db`  
- Single static binary  
- Clean Go codebase (Cobra + SQLite)

---

## 📦 Installation (developer)

```
git clone https://github.com/rexdavinci/snip.git
cd snip
go install ./cmd/
go build -o snip ./cmd/snip
```

---
## 🧠 Quickstart
### Add a snippet
`echo -e "echo hello world" | ./snip add --title "hello" --tags demo --lang bash`

### List snippets
`./snip list`

### Search snippet
`./snip search hello`

### Get a snippet
`./snip get 1`

### Copy to clipboard
`./snip get 1 --clip`

### Edit metadata
`./snip edit 1 --title "new title" --tags go,cli`

### Edit body using editor
`./snip edit 1`

### Export/Import
`./snip export --file snippets.json`
`./snip import --file snippets.json`


## 🛣️ Roadmap
[ ] AES‑GCM encryption

[ ] Fuzzy search (Bleve)

[ ] Snippet categories & favorites

[ ] Sync via Git/Gist (optional)

[ ] Web UI (snip serve)

[ ] VS Code extension


## 🤝 Contributing
We welcome contributions!
See [Looks like the result wasn't safe to show. Let's switch things up and try something else!] for details.