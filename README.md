# wtui

A terminal UI for browsing your own WhatsApp chats, built on top of
[wacli](https://wacli.sh). Chat list on the left, messages on the right,
with images and stickers rendered inline (and full-size, in a kitty overlay)
if you're using [kitty](https://sw.kovidgoyal.net/kitty/).

## Requirements

- [wacli](https://wacli.sh/quickstart.html), installed, logged in, and
  running `wacli sync --follow` in the background to keep its local
  session store up to date.
- Go 1.27+ to build.
- kitty terminal (optional) for inline image/sticker previews and the
  `o` full-size overlay viewer. Falls back to opening media with your
  OS's default viewer otherwise.

## Build

```sh
go build -o wtui .
```

## Run

```sh
./wtui
```

## Keys

| Key                  | Action                          |
| --------------------- | -------------------------------- |
| `↑`/`↓`, `j`/`k`      | move selection                   |
| `gg` / `G`            | jump to first / last             |
| `ctrl+d` / `ctrl+u`   | half-page scroll (message pane)  |
| `tab`                 | switch focus between panes       |
| `enter`, `l`, `→`     | open the selected chat (marks it read) |
| `o`                   | open the selected image/sticker full-size, in a kitty overlay over wtui (q closes) |
| `h`, `←`, `esc`       | back to the chat list             |
| `q`, `ctrl+c`         | quit                              |

While composing, type `:` plus two or more letters (e.g. `:thu`) for an
emoji dropdown: `tab`/`enter` inserts, `↑`/`↓` moves, `esc` dismisses.
Matching is fuzzy, so it also finds emoji by meaning (`:happy`, `:haha`,
`:love`, `:idk`), by abbreviation (`:thmup`) and through typos (`:fier`,
`:cofee`). Typing a full shortcode with its closing colon (`:thumbsup:`)
replaces it with 👍 right away.

Selecting an image or sticker message auto-loads and shows it inline,
right below its marker line.

## How it works

wtui never talks to WhatsApp directly — every chat, message, and media
download goes through shelling out to the `wacli` CLI, which reads and
writes its own local session store. Opening a chat sends real read
receipts via `wacli chats mark-read`.

New-message notifications live in the separate `wa-notify` project.
