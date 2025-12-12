#  Steepman

A TUI (Terminal User Interface) API client inspired by Postman, built with Go and Bubble Tea. Navigate with vim-like keybindings for a keyboard-centric workflow.

## Features

- 🎨 Beautiful terminal UI with Bubble Tea and Catppuccin Mocha theme
- ☕ ASCII art splash screen with coffee cup
- ⌨️  Vim-like modal editing (NORMAL/INSERT modes)
- 🚀 Support for all HTTP methods (GET, POST, PUT, DELETE, PATCH)
- 📝 Request headers and body editing
- 📊 Response viewing with JSON pretty-printing
- 📚 Collections - organize and save requests (like Postman)
- 💾 Persistent storage in `~/.steepman/collections/`

## Installation

```bash
go build -o steepman
```


## Screenshots
![Splash Screen](./Images/SplashScreen.png)

![Main](./Images/Main.png)

![Collections/Requests](./Images/Collections.png)

## Usage

Run the application:
```bash
./steepman
```

### Keybindings

Steepman uses **Vim-like modal editing**. You start in **NORMAL** mode for navigation, and press `i` to enter **INSERT** mode for editing fields.

#### Normal Mode (Navigation)
- `i` - Enter INSERT mode to edit the current field
- `h` / `l` - Cycle through HTTP methods
- `j` - Move to next panel (down)
- `k` - Move to previous panel (up)
- `Ctrl+s` - Send HTTP request
- `C` (Shift+c) - Open collections view
- `q` - Quit application

#### Insert Mode (Editing)
- `Esc` - Return to NORMAL mode
- Type freely to edit URL, headers, or body

#### Collections Mode (press `C` to enter)
- `j` / `k` - Navigate up/down through collections and requests
- `Enter` - Load selected request
- `n` - Create new collection
- `s` - Save current request to collection
- `d` - Delete selected collection or request
- `Esc` - Return to normal mode

#### Input Mode (when saving/creating)
- `Enter` - Confirm input
- `Esc` - Cancel

#### Delete Confirmation Mode
- `y` / `Y` - Confirm deletion
- `n` / `N` / `Esc` - Cancel deletion

#### Panels
1. **URL Panel** - Enter request URL and select HTTP method
2. **Headers Panel** - Add request headers (one per line: `Key: Value`)
3. **Body Panel** - Enter request body (JSON, XML, etc.)
4. **Response Panel** - View response data and status code

### Collections

Collections allow you to organize and save requests for later use, just like in Postman:

1. Press `C` (Shift+c) to open collections view
2. Press `n` to create a new collection
3. Configure your request (method, URL, headers, body)
4. Press `C` then `s` to save the current request
5. Navigate with `j/k` and press `Enter` to load a saved request
6. Press `d` to delete the selected collection or request (confirmation required)

**Safety Features:**
- Delete operations require confirmation (`y` to confirm, `n` or `Esc` to cancel)
- Collections are stored as JSON files in `~/.steepman/collections/`

## Project Structure

```
steepman/
├── main.go         # Entry point
├── model.go        # Application state and data model
├── update.go       # Event handling and state updates
├── view.go         # UI rendering
├── styles.go       # Catppuccin Mocha styling with Lipgloss
├── http.go         # HTTP client implementation
└── collection.go   # Collections management and persistence
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components

## Implemented Features

- ✅ HTTP request execution (GET, POST, PUT, DELETE, PATCH)
- ✅ JSON response pretty-printing
- ✅ Request collections with save/load
- ✅ Persistent storage
- ✅ Catppuccin Mocha color theme

## TODO

- [ ] Request history
- [ ] Environment variables support
- [ ] Authentication helpers (Bearer, Basic, OAuth)
- [ ] Response syntax highlighting
- [ ] Export requests as curl commands
- [ ] Import from Postman collections
- [ ] Query parameters UI
- [ ] Response headers display

## License

MIT
