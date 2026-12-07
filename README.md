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

resb is a tool that allows you to generate a resume using HTML/CSS templates and JSON data.
It follows the [JSON Resume](https://jsonresume.org/) standard for structuring resume data.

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

Create a JSON file with your resume data. See [examples/example.resume.json](examples/example.resume.json) for a full example.

```shell
resb local -f resume.json
```

This writes `output/resume.pdf` in the current directory, named after your JSON file, plus `output/resume.html`. Options:

- `-n cv.pdf` sets the PDF file name.
- `-u ./my-ui` uses your own templates instead of the built-in ones. See [Custom templates](#custom-templates).

`local` is the default command, so `resb -f resume.json` works too.

## Architecture

![Architecture](docs/architecture.png)

The `local` command and the API both go through the render module (`internal/render`). It renders the chosen template with labels from `ui/locales`, then headless Chrome prints the page to PDF.

## API Usage

To use resb as an API, follow these steps:

Start the server:

```shell
resb server
```

From a clone, `make server` does the same.

You can also use Docker to run the server:

```
make docker-build
make docker-run
```

Send a POST request to `http://localhost:9000/pdf` with the JSON resume data in the request body.
You can use the example JSON data provided in [examples/example.resume.json](examples/example.resume.json).

The server will generate the resume in PDF format and return it as a response.

e.g example json data request in [examples/example.resume.json](examples/example.resume.json)

## Templates

resb provides the following templates for generating resumes:

- Classic: [Example](examples/example.classic.pdf)
- Basic: [Example](examples/example.basic.pdf)
- Simple: [Example](examples/example.simple.pdf)
- Oldman: [Example](examples/example.oldman.pdf)
- Stackoverflow: [Example](examples/example.stackoverflow.pdf)
- Figacy: [Example](examples/example.figacy.pdf)
- Modern: [Example](examples/example.modern.pdf)

To use a specific template, specify the template name in the JSON resume data:

```json
  "template": "classic"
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

Then set `"template": "mytheme"` in your resume and run:

```shell
resb -f resume.json -u ./my-ui
```

The folder replaces the built-in themes and translations. Copy the ones you want to keep from [`ui/`](ui).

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

If you want to include an image in your resume, provide the image URL in the JSON resume data:

```json
 "image": "https://i.imgur.com/tHA5l7T.jpg"
```

Upload your image to a service like [imgur](https://imgur.com/) and copy the direct link.

## Languages

resb supports multiple languages for your resume, allowing you to create your resume in a language that suits
your needs. The default language is English (en), but you can choose to use other supported languages as well.

Currently, the following languages are supported:

- English (en)
- French (fr)

This will automatically translate labels such as "Education," "Experiences," and other sections based on the chosen
language.

To set the language for your resume, include the following field in the JSON resume data:
e.g [examples/example.resume.json](examples/example.resume.json)

```json
"lang": "fr"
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

- [x] Parse data to HTML
- [x] Generate PDF
- [x] Build an API
- [x] Handle multiple languages (i18n)
- [x] Add tests for rendering, the API and the PDF printer
- [ ] Expand template options
- [ ] Implement automatic translation support

## How to Contribute

If you want to contribute you can read [Contributing](CONTRIBUTING.md)

## License

This project is under [MIT License](LICENSE)
