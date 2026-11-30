# w3y

A terminal reader for web articles. The name follows w3m ("WWW wo miru",
to see the WWW): w3y is "WWW wo yomu", to read it. It borrows w3m's keys
and layout ideas but is not a w3m fork, and has few of its features.

A page opens as its main text only, with the navigation, sidebars, ads
and footers taken away, the way a browser's reader view shows it. Links in the text can be followed and
open in reader mode too; back, tabs and session restore keep the reading
going. When the extraction misses something, `v` shows the full page.

It reads what the server sends: pages that build their text with
JavaScript show little or nothing, and it does not submit forms, keep
cookies across runs, or show images.

## Install

Download a binary from the
[releases page](https://github.com/zinrai/w3y/releases).

## Usage

```sh
w3y
```

It takes no URL. The first start asks for a URL; later starts
restore the tabs open at the last quit. Press `U` to go to another URL or
`T` to open one in a new tab. Type the full URL: `https://...`,
`http://...`, or `file:///absolute/path` for local files. Nothing is
guessed, so `example.com` or `./notes.html` is refused.

The status line shows `[reader]` while the article is shown and `[page]`
for the full page. A page with no article found opens as the full page.

The session is written to `$XDG_STATE_HOME/w3y/session.json`
(`~/.local/state/w3y/session.json` without it) after every page
change and on quit: every tab with its history, and for each page the
mode and the scroll position. Point `XDG_STATE_HOME` elsewhere to keep a
separate set of tabs.

Pages are fetched again on restore; only URLs, modes and positions are
saved. Cookies are kept in memory for the run so that sites which need
them load, and are gone on quit.

## Keys

| Key | Action |
|---|---|
| `j` `k` / Down Up | Cursor down / up |
| `Space` `b` / PgDn PgUp | Next / previous page |
| `g` `G` | First / last line |
| `Tab` `Shift-Tab` | Next / previous link |
| `Enter` | Follow link |
| `v` | Switch between article and full page |
| `B` | Back |
| `U` | Go to URL |
| `R` | Reload |
| `c` | Show current URL |
| `T` | Open URL in new tab |
| `Ctrl-T` | Open link in new tab |
| `{` `}` | Previous / next tab |
| `Ctrl-Q` | Close tab |
| `Ctrl-L` | Redraw |
| `q` | Quit |

In the URL prompt, `Enter` accepts, `Esc` cancels, `Backspace` deletes
the last character and `Ctrl-U` clears the line.

Lines wider than the screen, such as long preformatted text, are cut at
the right edge.

## Options

`-version` prints the version and exits.

## Width of ambiguous characters

Characters of ambiguous East Asian width are one column wide. Set
`RUNEWIDTH_EASTASIAN=1` if your terminal draws them two columns wide.

## License

This project is licensed under the [MIT License](LICENSE).
