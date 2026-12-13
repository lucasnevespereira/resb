<div align="center">

<img src="docs/brand/logo.svg" alt="" width="96" />

# resb (resume builder)

Build your resume with HTML/CSS and JSON Data.

</div>

## Table of Contents

- [Introduction](#introduction)
- [Installation](#installation)
- [Usage](#usage)
- [Architecture](#architecture)
- [API Usage](#api-usage)
- [Templates](#templates)
- [Skills](#skills)
- [Image](#image)
- [Languages](#languages)
- [Date Formats](#date-formats)
- [Roadmap](#roadmap)
- [How to Contribute](#how-to-contribute)
- [License](#license)

## Introduction

resb turns a JSON resume into a PDF, using HTML/CSS templates.

The data follows the [JSON Resume](https://jsonresume.org/) format, so you can bring an existing file.
resb adds a few optional fields on top, like `meta.template` to pick a template and `softSkills`.
Sections no template renders yet, like `awards`, are skipped with a warning.

## Installation

resb prints PDFs with headless Chrome, so you need [Google Chrome](https://www.google.com/chrome/) or Chromium installed.

With Go:

```shell
go install github.com/lucasnevespereira/resb@latest
resb -v
```

Or run it from a clone, without installing:

```shell
git clone https://github.com/lucasnevespereira/resb.git
cd resb
make local file="examples/example.resume.json"
```

## Usage

Start from the sample resume, then build it:

```shell
resb init            # writes resume.json
resb -f resume.json  # writes output/resume.pdf and output/resume.html
```

Options:

- `-t modern` picks the template and `-l fr` the language, overriding `meta` in the file.
- `-n cv.pdf` writes `output/cv.pdf`. Give a path to write elsewhere: `-n ~/Documents/cv.pdf`.
- `-w` rebuilds whenever the resume, or the `-u` folder, changes. Open the PDF or HTML next to your editor.
- `-u ./my-ui` uses your own templates instead of the built-in ones. See [Custom templates](#custom-templates).

resb warns about data that would not make it into the PDF:

- keys it does not use, at any depth, so a typo like `"startdate"` does not go unnoticed: `warning: ignoring "work.startdate", did you mean "startDate"?`
- sections the template does not show: `warning: template figacy does not show volunteer`

`resb -f` is short for `resb local -f`.

## Architecture

![Architecture](docs/architecture.png)

The render module (`internal/render`) fills the chosen template with your data and the labels from `ui/locales`. Headless Chrome (`internal/chrome`) then prints the page to PDF.

The `local` command checks your keys, gets the HTML from the render module and prints it itself, so it can save the HTML next to the PDF. The API calls `render.PDF` and returns the bytes.

The diagram is drawn from [`docs/architecture.json`](docs/architecture.json) with [archify](https://github.com/tt-a1i/archify).

## API Usage

To use resb as an API, follow these steps:

Start the server:

```shell
resb server
```

From a clone, `make server` does the same. It listens on port 9000, or on `$PORT` when set.

Or with Docker, which bundles Chromium:

```shell
make docker-build
make docker-run
```

Send your resume JSON to `/pdf` and get the PDF back:

```shell
curl -X POST --data-binary @examples/example.resume.json localhost:9000/pdf -o resume.pdf
```

Bodies are capped at 5 MB and at most 4 PDFs print at once. Extra requests wait their turn.
`GET /status` answers `{"status":"OK"}` for health checks.

## Templates

resb provides the following templates for generating resumes:

- Classic: [Example](examples/example.classic.pdf)
- Basic: [Example](examples/example.basic.pdf)
- Simple: [Example](examples/example.simple.pdf)
- Oldman: [Example](examples/example.oldman.pdf)
- Stackoverflow: [Example](examples/example.stackoverflow.pdf)
- Figacy: [Example](examples/example.figacy.pdf)
- Modern: [Example](examples/example.modern.pdf)
- Linkedin: [Example](examples/example.linkedin.pdf)

Pick one under `meta` in the resume data, or with `-t` on the command line. The default is `classic`.

```json
"meta": { "template": "modern" }
```

### Custom templates

To use your own theme without rebuilding resb, put it in a folder shaped like [`ui/`](ui):

```text
my-ui/
├── templates/
│   └── mytheme/
│       ├── _mytheme.gohtml   # root file, its name starts with _
│       └── ...
└── locales/
    ├── en.json               # required
    └── fr.json
```

Then build with it. `-w` rebuilds on every save, which helps while you work on the theme:

```shell
resb -f resume.json -u ./my-ui -t mytheme -w
```

The folder replaces the built-in themes and translations. Copy the ones you want to keep from [`ui/`](ui).

Templates are Go [`html/template`](https://pkg.go.dev/html/template) files. They see the resume fields at the root (`.Basics`, `.Work`, `.Education`, `.Meta`, ...) and the translated section titles in `.Labels`, like `{{.Labels.Education}}`. These helpers are available:

| Helper | Does |
| --- | --- |
| `formatDate "Jan 2006" .StartDate .Meta.Lang` | formats a date in the resume language |
| `displayLocation .Basics.Location` | `City, Region, Country` (variants: `displayLocationWithSlash`, `WithHyphen`, `WithCommaAndHyphen`, `WithCommaAndSpace`, `WithSpaces`) |
| `getFirstName` / `getLastName` | splits `.Basics.Name` at the first space |
| `trimURLPrefix` | drops `https://` and `www.` for display |
| `imageSrc` | use for `<img src>`, so embedded `data:` photos are kept |
| `paragraphLineFeeds` | turns line breaks into paragraphs |
| `evaluate` | prints text as raw HTML, like `<mark>` in highlights |
| `isLast $i (len .Work)`, `lowerEq`, `lower` | small comparisons for separators and conditions |

## Skills

A skill can be listed on its own, or used as a category grouping several
technologies through the `keywords` field:

```json
"skills": [
  { "name": "Cloud", "keywords": ["AWS", "Google Cloud", "Azure"] },
  { "name": "Bash/Python" }
]
```

When `keywords` is filled, templates render the name as the category label
followed by its technologies. When it is empty or absent, only the name is
rendered, so existing resume data keeps working unchanged.

## Image

Set `basics.image` to a URL or to a file path, relative to the resume file:

```json
"basics": { "image": "photo.jpg" }
```

The CLI embeds local files in the page. Through the API, use a URL or a `data:` URI.

## Languages

resb supports multiple languages for your resume, allowing you to create your resume in a language that suits
your needs. The default language is English (en), but you can choose to use other supported languages as well.

Currently, the following languages are supported:

- English (en)
- French (fr)

This will automatically translate labels such as "Education," "Experiences," and other sections based on the chosen
language.

Set it under `meta`, or with `-l` on the command line. Regional codes like `fr_FR` work too.

```json
"meta": { "lang": "fr" }
```

## Date Formats

resb supports the following date formats:

- `2006-01-02` (e.g., "2024-07-09")
- `2006-01` (e.g., "2024-07")
- `January 2 2006` (e.g., "July 9 2024")
- `January 2006` (e.g., "July 2024")
- `2006` (e.g., "2024")

Example of date fields in JSON resume data:

```json
{
  "education": [
    {
      "institution": "University of Example",
      "area": "Computer Science",
      "studyType": "Bachelor",
      "startDate": "2015-09-01",
      "endDate": "2019-06-30"
    }
  ],
  "work": [
    {
      "company": "Example Corp",
      "position": "Software Engineer",
      "startDate": "2020-01",
      "endDate": "2024-07"
    }
  ]
}
```

## Roadmap

Next up: Chrome tests in CI, warnings for images that fail to load, Letter paper and a JSON schema.
Then: tailored variants per job, a GitHub Action and Markdown in text fields.
See [ROADMAP.md](ROADMAP.md) for the full list.

## How to Contribute

If you want to contribute you can read [Contributing](CONTRIBUTING.md)

## License

This project is under [MIT License](LICENSE)
