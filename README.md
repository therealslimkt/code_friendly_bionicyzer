# code_friendly_bionicyzer

**A** **comman**dline **to**ol **whi**ch **conv**erts **plain**text **in**to **bio**nic **read**ing **rea**dy **mark**down **tex**t. **Th**e **mark**down **gener**ated **b**y **th**e **to**ol **ca**n **ren**der **bio**nic **read**ing **i**n **vsc**ode **prev**iew, **git**hub **REA**DME **et**c.

It can be used along with `gum` to do bionic reading on terminal.

## Install

Install Go (macOS, via Homebrew):

```sh
brew install go
```

Clone the repo: `git clone https://github.com/therealslimkt/code_friendly_bionicyzer`

Install dependencies: `go mod tidy`

Build the tool: `go build -o bionicyzer`

_Then copy the `bionicyzer` tool to `~/.bin` and set the path to that folder. `export PATH=$PATH:~/.bin/`_

## Usage

The `bionicyzer` tool reads from `stdin` and outputs to `stdout`.


To run the tool, use the command: 

```sh

echo "This is an example" | bionicyzer > bionic-out.md

```

We can convert a plain text file into bionic ready markdown file

```sh
cat file.txt | bionicyzer > output.md

```

Markdown files can be converted in place too:

```sh
bionicyzer < notes.md > notes.bionic.md
```

## Markdown handling

Markdown structure is left alone so the output still renders (and stays
readable). The following pass through untouched:

- Fenced code blocks (` ``` ` and `~~~`) and indented (4-space) code blocks
- Inline code spans
- Images and links, including reference-style ones and `data:` URIs —
  `![alt](src)`, `[text](href)`, `[image1]: <data:image/png;base64,...>`
- Raw HTML tags and autolinks
- Text that is already emphasised — `**bold**`, `*italic*`, `__bold__`
- YAML front matter
- Structural markers: heading `#`, blockquote `>`, and list bullets

Leading whitespace is preserved, so nested lists keep their indentation. A
word that only partly overlaps a protected span is left alone entirely, which
makes the transform idempotent: running the tool twice changes nothing.

There is no line-length limit, so documents with very long paragraphs or
large embedded base64 images are handled without truncation.

## Extracting embedded images

Documents exported from research tools often inline their images as base64
`data:` URIs. `bionicyzer` passes these through untouched, but a single
image can occupy a 300,000-character line, and most editors stop rendering
a preview at that point — VS Code's markdown preview simply stays blank.

`extract_images.py` moves those images out into real files:

```sh
python3 extract_images.py notes.bionic.md
```

Reference definitions of the form

```
[image1]: <data:image/png;base64,iVBORw0...>
```

are decoded to `assets/image1.png` and rewritten as `[image1]: assets/image1.png`.
The images still render, and the markdown becomes small enough to preview.
On a 382KB research document this cut the file to 54KB and the longest line
from 294,818 characters to 1,557.

Keep the generated `assets/` directory alongside the markdown file, since
the rewritten paths are relative.

## License
This tool is licensed under the MIT License - see the LICENSE file for details.

## Contributing
To contribute to this tool, please fork this repository and create a pull request with your changes.
