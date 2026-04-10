A simple diary app for the terminal, inspired by [Mini Diary](https://github.com/samuelmeuli/mini-diary). Rewrote in Go to get rid of the Electron bloat.

![password screen](screenshots/password.png)
![editor view](screenshots/editor.png)

## Features

- Encrypted data
- Compatible with [Mini Diary](https://github.com/samuelmeuli/mini-diary)
- Calendar view with vim keybindings
- Full-text search across all entries
- Export to JSON

## Building

Requires Go 1.21+.

```sh
git clone https://github.com/hassannawaz1210/minidiary.git
cd minidiary
go build -o minidiary .
```

## Installing

Move the binary somewhere in your `$PATH`:

```sh
sudo mv minidiary /usr/local/bin/
```

## Usage

```sh
# Opens or creates a diary at the default location
# (~/.config/Mini Diary/mini-diary.txt)
minidiary

# Or point it at a specific file
minidiary -file /path/to/diary.txt
```

If the file doesn't exist yet, you'll be asked to set a password and a new diary will be created.

## Keybindings

### Calendar

| Key | Action |
|-----|--------|
| `h` / `l` | Previous / next day |
| `k` / `j` | Previous / next week |
| `H` / `L` | Previous / next month |
| `t` | Jump to today |
| `g` | Go to a specific date |
| `e` / `Enter` | Edit entry |
| `/` | Search |
| `d` | Delete entry |
| `x` | Export to JSON |
| `s` / `Ctrl+S` | Save |
| `q` | Quit (prompts if unsaved) |
| `Ctrl+C` | Save and quit |

### Editor

| Key | Action |
|-----|--------|
| `Tab` | Insert tab |
| `Shift+Tab` | Back to title |
| `Ctrl+S` | Save |
| `Ctrl+R` | Clear entry (asks first) |
| `Esc` | Stop editing |

### Title

| Key | Action |
|-----|--------|
| `Enter` / `Tab` | Move to body |
| `Esc` | Stop editing |

---

This project was vibe coded.