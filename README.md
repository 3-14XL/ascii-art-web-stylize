
# Project ascii-art-web -option:stylize

## Description

A web-based generator project designed to convert text into ASCII art on a server deployed with Go, using a web browser

## Authors

- Rafaela Pessanha Souza
- Johann Maugis

## Project Structure

```bash
asciiart-web/
├── ascii/
│   └── ascii.go                  # Core ASCII art generation logic
├── banners/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
├── web/
│   ├── client/
│   │   ├── statics/
│   │   │   ├── styles.css
│   │   │   └── images/           # Backgrounds, logo, etc.
│   │   └── templates/
│   │       ├── index.html
│   │       ├── result.html
│   │       ├── 400.html
│   │       ├── 404.html
│   │       ├── 405.html
│   │       └── 500.html
│   └── server/
│       └── handlers/
│           ├── handlers.go       # HTTP handlers
│           └── handlers_test.go  # Handler tests
├── go.mod
└── main.go                       # Application entry point
```

## Features

- **Web interface** for converting text into ASCII art
- **Three banner styles**: `standard`, `shadow`, and `thinkertoy`
- **Accent handling**: automatically converts accented and non-ASCII characters (e.g. `é`, `ç`, `ñ`, `€`) to their closest ASCII equivalents
- **Multi-line support**: handles newlines in the input text
- **Custom error pages** for 400, 404, 405, and 500 responses
- **Responsive design** with light/dark mode support

## Prerequisites

- [Go](https://go.dev/dl/) 1.16 or later

## Usage: how to run

1. To clone the repository, type the following in the terminal:

    ```bash
    git clone <https://zone01normandie.org/git/rpessanh/ascii-art-web.git>
    cd asciiart-web
    ```

2. Writing in the terminal to run the server:

    ```bash
    go run web/main.go
    ```

3. Open your browser and enter “localhost/8080” in the URL bar

4. Type the text in the textarea

5. Choose the banner

6. Click on send and it's done

## Usage

Start the server from the project root:

```bash
go run .
```

You should see:

```bash
Server starting on http://localhost:8080
Status: 200
```

Open your browser and navigate to:

```bash
http://localhost:8080
```

Enter your text, select a banner style, and click **Send** to see the result.

## Routes

| Route      | Method | Description                                   |
| ---------- | ------ | --------------------------------------------- |
| `/`        | GET    | Home page with the input form                 |
| `/result`  | POST   | Generates and displays the ASCII art          |
| `/statics/`| GET    | Serves static assets (CSS, images)            |

## Testing

Run all tests from the project root:

```bash
go test ./...
```

For verbose output:

```bash
go test -v ./web/server/handlers/
```

With a coverage report:

```bash
go test -cover ./...
```

> **Note:** Tests must be run from the project root (or via `go test ./...`) because the handlers rely on relative paths to templates and banner files. The test suite automatically locates the project root via `go.mod`.

## How It Works

1. The user submits text and a banner choice through the form on the home page.
2. `AsciiArtHandler` validates the request (POST method, non-empty fields, valid banner).
3. `GenerateAsciiArt` reads the selected banner file, normalizes accented characters, and maps each character to its 8-line ASCII representation.
4. The result is rendered into `result.html` and returned to the browser.

Each printable ASCII character (codes 32–126) occupies 9 lines in a banner file, with the art spanning 8 rows per character.

## Error Handling

| Status | Meaning                | When it occurs                          |
| ------ | ---------------------- | --------------------------------------- |
| 400    | Bad Request            | Missing text/banner or invalid banner   |
| 404    | Not Found              | Unknown route                           |
| 405    | Method Not Allowed     | Non-POST request to `/result`           |
| 500    | Internal Server Error  | Template or banner file read failure    |

## License

Content available under a [MIT license](https://en.wikipedia.org/wiki/MIT_License).
