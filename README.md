# ASCII Art Web

A Go web application that converts plain text into ASCII art using character patterns stored in banner files. It was built as a web development learning project.

## Features

- Generate ASCII art using Standard, Shadow or Thinkertoy banners.
- Preview all three banners with the same text.
- Change the interface theme using cookies.
- Export a generated result as a plain-text file.
- Validate input and display errors for invalid requests.

## Run locally

Requires Go 1.22.2 or later.

```bash
git clone https://github.com/MaryJane-09/ascii-art-web.git
cd ascii-art-web
go run .
```

Open http://localhost:8080/ascii-art in your browser. Enter text, select a banner and generate the result.

## How it works

1. The HTML form sends a request to the Go server.
2. The HTTP handler reads and validates the input.
3. The ASCII art package loads the selected banner and generates the text.
4. The server passes the result to an HTML template for display.

## Project structure

- `main.go` — HTTP routes, form processing, theme cookies and file export.
- `asciiart/` — input validation, banner loading and art generation.
- `banners/` — character patterns.
- `templates/` — HTML interface.
- `css/` and `static/` — styles and assets.

## My contribution

I implemented the backend, including the HTTP handlers, ASCII art logic, cookie handling and export. The frontend was developed with AI assistance and my guidance.

This project helped me practise Go, HTTP requests and responses, HTML templates, file handling and connecting a backend to a browser interface.

## Current limitation

Generated results are stored in shared server variables. This makes the application suitable for local, single-user learning rather than public multi-user deployment. Isolating each user's results and adding automated tests are future improvements.
