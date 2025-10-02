# Why tasks disappeared after restart

When you run `go run .`, Go builds a **temporary executable** in a cache folder. If your code stored `tasks.db` **next to the executable path**, the DB ended up in a temp directory that is deleted between runs — so data appeared to be lost.

## Fix applied

- Switched to **pure-Go** SQLite driver: `github.com/glebarez/sqlite` (no CGO needed).
- Changed `dbPath()` so the database is stored in a **stable location**:
  - First, it respects `TODO_DB_PATH` env var (you can point it anywhere).
  - Otherwise it uses the **current working directory** (the folder you run from).
  - As a fallback, it uses `%LocalAppData%/GoReactTodo/tasks.db` on Windows or `~/.go-react-todo/tasks.db` elsewhere.

## How to run

```powershell
cd <unzipped-backend-folder>
go mod tidy
go run .
```

Optional: set a custom DB path

```powershell
$env:TODO_DB_PATH = "C:\Users\admin\Desktop\mydb\tasks.db"
go run .
```