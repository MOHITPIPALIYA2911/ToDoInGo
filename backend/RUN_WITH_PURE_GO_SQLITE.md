# Run backend with pure-Go SQLite driver

This project was patched to use `github.com/glebarez/sqlite`, which does **not** require a C compiler.

## Steps (Windows PowerShell)

```powershell
cd <this-folder>  # the folder that contains go.mod
go mod tidy
go run .
```

If your code previously used driver name `"sqlite3"`, it has been replaced with `"sqlite"`.
If you previously imported `_ "github.com/mattn/go-sqlite3"`, it has been replaced with `_ "github.com/glebarez/sqlite"`.

## Notes
- No MSYS2 / GCC / CGO setup is needed.
- Your database files and SQL schema remain the same.