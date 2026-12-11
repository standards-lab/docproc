# Changelog

All notable changes to `docproc-mail` are documented here. The format follows [Keep a
Changelog](https://keepachangelog.com/en/1.1.0/), and the CLI adheres to [Semantic
Versioning](https://semver.org/spec/v2.0.0.html). Each release's section is headed by the version
its `tools/mail/vX.Y.Z` tag carries, and is the release's notes. Its JSON Lines, their `schema`
version included, the arguments, the exit codes, the warning format, and the media names are its
output contract: a change to them is a change here. This changelog covers docproc-mail only.

## [Unreleased]

## [v0.2.1] - 2026-12-11

### Changed

- The crate graph takes htmd 0.7.0 in place of 0.6.1. Its new converter options are opt-in, and the
  output is unchanged.
- The crate graph locks mail-parser 1.0.3, a patch release, in place of 1.0.2. Its fixes are to
  ISO-2022-JP text with two escape sequences in a row and to its own HTML-to-text conversion, which
  docproc-mail doesn't use; the output is unchanged.
- The crate graph locks byteorder 1.5.1 and sha2 0.11.3, patch releases, in place of 1.5.0 and
  0.11.2, the latter yanked; the envelope crate's lock takes sha2 0.11.3 too. The output is
  unchanged.
- The crate graph locks pin-project-lite 0.2.19, a patch release, in place of 0.2.18. The output is
  unchanged.
- The crate graph locks serde 1.0.230 and serde_json 1.0.157 in place of serde 1.0.229, yanked, and
  serde_json 1.0.154, clearing RUSTSEC-2026-0649, RUSTSEC-2026-0650, and RUSTSEC-2026-0659; the
  envelope crate's lock takes them too. The output is unchanged.
- The crate graph takes cfb 0.17.0 in place of 0.16.0, and locks mail-parser 1.0.4, a patch
  release, in place of 1.0.3. The output is unchanged.
- The crate graph locks block-buffer 0.12.2, cpufeatures 0.3.2, hybrid-array 0.4.16, memchr 2.8.4,
  and siphasher 1.0.5, patch releases, in place of 0.12.1, 0.3.1, 0.4.15, 2.8.3, and 1.0.4. The
  output is unchanged.

## [v0.2.0] - 2026-11-25

### Added

- A TNEF part of an `.eml` or an mbox message, of type `application/ms-tnef` or
  `application/vnd.ms-tnef` or named `winmail.dat`, is read through docproc-mail's own MS-OXTNEF
  reader, where it had given its message a warning and been listed as one `winmail.dat`
  attachment. Its attachments are the message's, in its place, an embedded message nested under its
  `message`, and its bodies come ahead of the message's own: its HTML, stored or recovered from its
  RTF, else the message's HTML, its text body, else the message's, and its RTF body's own text only
  where there is neither. A TNEF part that can't be read is a `skipped` attachment with the warning
  `skipped: the TNEF part can't be read (<reason>)`, and the rest of the message is read; an
  attribute whose checksum doesn't match its data is read, with a warning.

### Changed

- The crate graph locks htmd 0.6.1, a patch release, in place of 0.6.0. The output is unchanged.

## [v0.1.4] - 2026-11-22

### Changed

- The crate graph locks mail-parser 1.0.2 and encodify 1.0.3, patch releases, in place of 1.0.1
  and 1.0.2. The output is unchanged.
- A message's Markdown is made from its HTML body alone when it has one, else from its text body,
  else from its RTF body's own text, and appends nothing from another body. Markdown made from
  HTML had appended, as one paragraph, the sentences of the text body, or of the RTF body's text,
  that it lacked by the content rule; on plaso's store that grew 513 of 538 such messages by 2.1 M
  characters, the median one by 27%, mostly with sentences whose words the Markdown already held
  and tracking URLs that differ between the parts. The parts of a `multipart/alternative` are each
  an alternative version of the same information (RFC 2046 §5.1.4), so docproc-mail no longer runs
  the content rule, in any format, a clear-signed message's signed content included. The RTF
  body's text is now read only for a message with neither HTML nor a text body.
- A read repeats and copies less, with its output unchanged byte for byte: htmd's converter is
  built once a run rather than once a message; one scan of an HTML body's tags both counts its
  nesting and finds its `<img>` tags, allocating no tag name; a payload in memory is hashed where
  it lies rather than copied through a buffer, and a `data:` image's payload is hashed once; the
  pass that takes back htmd 0.6's escapes reads the Markdown once; and a text body's Markdown is
  made in one pass. With these changes and the content rule gone, a read of plaso's store takes
  1.50 s in place of 3.41 s, and of scale.mboxrd 4.07 s in place of 7.70 s, as docproc's
  `docs/mail-performance.md` records.

### Fixed

- A table in an RTF body reads one line per row. The RTF reader dropped `\cell` and `\row`, so a
  row's cells ran together and its rows into one line. Now `\cell` and `\nestcell` are read as a
  tab, so a row's cells are separated by single spaces in the Markdown, and `\row`, `\page`, and
  `\sect` as line breaks, as `\par` and `\line` are; a nested table's `\nonesttables` fallback is
  skipped, so its text is read once. This holds for the HTML recovered from an RTF body and for
  an RTF body's own text.
- A `.msg` or `.pst` message whose class is `IPM.Note.SMIME`, or ends in `.SMIME`, compared
  without regard to case, has the warning an opaque S/MIME part gives, `it holds an S/MIME part
  (application/pkcs7-mime), encrypted or opaquely signed, whose content is not read`, whatever
  its attachments; it had none, so its Markdown, empty or partial, read as all there was. It is
  still read. A clear-signed `IPM.Note.SMIME.MultipartSigned` message has no such warning.
- A clear-signed `.msg` or `.pst` message, class `IPM.Note.SMIME.MultipartSigned` compared
  without regard to case, that stores no body of its own has its Markdown made from the text and
  HTML bodies of its `multipart/signed` attachment, chosen as an `.eml`'s signed content's are;
  it had no Markdown, since such a message keeps its readable text in that attachment alone.
  A body the message does store is kept as before. The attachment is still listed as stored, and
  the signed content's own attachments are not listed.
- A rights-managed message, in any format, has a warning, `it is a rights-managed message
  (message.rpmsg), whose encrypted content is not read`; it had none, so its placeholder body read
  as all there was. Its sign is an attachment named `message.rpmsg`, or, in an `.eml` or an mbox,
  a `Content-Class: rpmsg.message` header, each compared without regard to case, and it is warned
  once whichever it has. It is still read: its placeholder body is its Markdown, and the
  `message.rpmsg` attachment is listed.

## [v0.1.3] - 2026-11-19

### Changed

- The crate graph locks pin-project-lite 0.2.18, a patch release, in place of 0.2.17. The
  output is unchanged.
- An input that is missing, a directory, or without read permission is refused, still exit 3,
  with a reason that says which and names the input's path as given, after it: `no such file:
  <path>`, `is a directory: <path>`, or `permission denied: <path>`, in place of `the input can't
  be read:` and the operating system's message. Every other refusal and warning reads as before.

## [v0.1.2] - 2026-11-18

### Changed

- The crate graph locks uuid 1.29.3, a patch release, in place of 1.29.2. The output is
  unchanged.
- HTML is made into Markdown by htmd 0.6 in place of 0.5.6, over its default DOM, ego-tree
  (ISC), which the third-party notices now list; markup5ever_rcdom leaves the crate graph. The
  Markdown of every recorded message is unchanged. htmd 0.6 escapes more of the text than 0.5.6
  did, and an escape it adds is kept only where CommonMark would otherwise read the Markdown
  differently: a text `&`, `$`, or `~` is bare, but an `&` that could begin a character reference
  and a `~` run that would strike text through or open a code fence. A heading in a table cell
  stays a heading, as before. Where output differs, it reads at least as faithfully:
  - a link's text keeps its leading and trailing whitespace inside the brackets, and a line
    ending in it is written `&#10;`, as htmd 0.6 writes a link;
  - a link's or an image's title is written whole, its edge whitespace and blank lines kept;
  - an `<img>` is linked by its `src` alone, and one without a `src` is left out, as htmd 0.6
    reads it;
  - a `+` alone, a `1)`, or a `<` that could begin an autolink at the start of a text, which
    CommonMark would read as a list item or a link, is now escaped;
  - a `<span class="math math-inline">` or `math-display` is written as math, `$…$` or `$$…$$`.

### Removed

- The warning for an HTML body that holds every private-use character, which made no Markdown:
  docproc-mail no longer stands a private-use character in for a text `&`, so every such body
  makes its Markdown.

## [v0.1.1] - 2026-11-16

### Fixed

- A link's or an image's destination in a message's Markdown reads back as its target. htmd
  escaped only its parentheses, so `\\server\Team Notes\plan.docx` read back with one leading
  backslash, and a target holding `&amp;` as one holding `&`. Links and images are now written by
  docproc-mail's own handlers, through the destination rule docproc's Rust tools share, stated by
  tools/envelope/cases.json: each `\` is escaped, and so is a `&` that could begin a character
  reference; a target holding whitespace, a control character, `<`, or `>` is written within angle
  brackets, its `<` and `>` escaped; any other is written bare, its parentheses escaped. A line
  ending or a NUL, which no destination can hold, is percent-encoded. Link text, media names,
  `inline`, and the unmatched-source warning are as before.
- A link's or an image's title, and an image's alt text, in a message's Markdown read back as
  written. htmd escaped only their `"`, so a `\` before punctuation, or an `&amp;`, read back as
  something else. A title is now written by the title rule docproc's tools share, stated by
  tools/envelope/cases.json: each `\` and `"` is escaped, and so is a `&` that could begin a
  character reference; a line feed between its lines is written `&#10;`, so the title keeps to one
  line. An alt text's lines are escaped as literal text. Both keep their lines trimmed and their
  blank lines dropped.
- The text of a message's Markdown made from HTML reads back as written: its paragraphs, link
  text, list items, and table cells. htmd wrote a text `&` as itself, so a body whose text held a
  literal `&amp;` or `&#59;` read back as `&` or `;`. A `&` of the HTML's text that could begin a
  character reference, by the test the destination and title rules use, is now written `\&`, but
  within a code span or a code block, where CommonMark reads none. Any other `&`, as in `AT&T`,
  is written as itself, as before. Each is marked, before htmd writes the Markdown, by a
  private-use character the body doesn't hold; a body with a text `&` that holds every one is
  left without Markdown, warned of as `the Markdown body can't be made into Markdown (it holds every
  private-use character); left out`.

### Added

- The release archive's `THIRD-PARTY-NOTICES.txt` gives the notices of the Rust standard library
  and musl libc, which the static binary links, after its crates': the MIT License under which
  each is given, their copyright, and where the standard library's own third-party notices and
  musl's `COPYRIGHT` are. The binary is unchanged.

## [v0.1.0] - 2026-11-13

The first release. docproc-mail was copied, in one commit, from spike-ai-pipeline-mail v0.3.1
(9cbbdd3), its schema `"1"` CLI, renamed, and reworked into docproc's system tool; Changed says
how it differs from the spike. The spike's findings, its scorer, and its scale fixtures stay in
the spike.

### Added

- `docproc-mail [--media <dir>] [--after <id>] <input>`, `--version`, and `--help`, the arguments
  parsed by hand: a static musl binary on Rust 1.100.0 for linux-x64 and linux-arm64, overflow
  checks on in release, its crate graph locked. `--version` prints the version, then `schema 2`;
  `--help` prints the usage to stdout and exits 0.
- Schema `"2"` JSON Lines: a `store` line, then a `.pst`'s `folder` lines, and a `message` line
  per message, with a `skipped` line wherever a record can't be read. Output is byte-identical
  for the same input, pinned by a `.jsonl` and a `.stderr` golden for every committed input, the
  MIME group's `.eml` files, its mboxrd and mbox, and the generated `.eml` files among them, all
  run against the release binary.
- `smtp_address` on an Exchange (`EX`) address: a recipient's from `PidTagSmtpAddress`
  (0x39FE), the sender's from `PidTagSenderSmtpAddress` (0x5D01), left out when absent.
- A message's optional `media`: each `data:` image its Markdown links, written as media with no
  attachment record.
- Markdown for a message whose only body is plain RTF or `\fromtext` RTF, read from the RTF's own
  text.
- The content rule: when the Markdown is made from HTML, the sentences of the text body, or of
  the RTF body's text, that the Markdown lacks are appended in order, as one escaped paragraph.
  It is the shared crate's, `tools/envelope`, on ICU4X 2.4.0 (Unicode 18.0.0) and pulldown-cmark
  0.13.6, with its own linear-space Myers alignment, falling back to sentence membership past
  10,000 edits.
- Warnings for an HTML body nested past 512 open elements, a TNEF part, an opaque S/MIME part,
  an image source that names nothing, and a `.pst` folder a hierarchy table names twice.
- Refusals: an mbox none of whose entries is a message, with nothing on stdout.
- The common envelope, through the shared crate: stderr lines `docproc-mail: warning: <where>:
  <what>` and `docproc-mail: error: <reason>`, escaped, a reason never leading with the input
  path; exit codes 0 read, 1 stdout or media not written, 2 usage, 3 refused before any output, 4
  a fault of its own.
- Releases: `docproc-mail-vX.Y.Z-linux-x64.tar.gz` and `-linux-arm64.tar.gz`, each holding the
  binary, LICENSE, and THIRD-PARTY-NOTICES.txt, with `SHA256SUMS`; a release is refused unless the
  binary's `--version` is the tag's and it requires no glibc symbol.

### Changed

- `--attachments <dir>` is now `--media <dir>`; the media directory is created once the input is
  read. `--after <id>` resumes as before.
- A message's Markdown is its `markdown` field; `body`, with its `text`, `html`, `rtf`, and
  `derived` bodies, is gone. A folder's `display_name`, its `path`'s last name, is gone.
- `inline` means the Markdown links the attachment, in every format, no longer `ATT_MHTML_REF`
  in MAPI or an inline Content-Disposition in MIME. Image sources are rewritten to media names: a
  percent-decoded `cid:` matched to `content_id`, any other source to the Content-Location.
  Attachments, a nested message's included, are read before the Markdown.
- The Markdown comes from the first of stored HTML, HTML recovered from the RTF, the text body,
  then the RTF's own text. A text body is escaped by the shared literal-text escape, no longer
  through html5ever and htmd.
- A `.pst` warning's `<where>` names folders by node id (`folder 32802, message 2097188,
  attachment 5`), no longer by display-name path; a colon followed by a space in `<where>` is
  escaped.
- A usage error is an `error:` line followed by the usage, and `--version` or `--help` with a
  stdout that can't be written exits 1.
- Faults stay within one record: the guard wraps the read, the mapping, and the Markdown, so a
  fault there is that record's `skipped` line, and stdout is flushed after each message. A `.pst`
  folder cycle is a `skipped` folder, `already read`, in the walk and the `--after` pre-walk. A
  compressed RTF whose stated size is more than nine times what its data can yield is not
  decompressed, with a warning.
- A leading UTF-8 byte-order mark is skipped. A `.pst` attachment is hashed and written from the
  reader's buffer, with no copy.
- PT_STRING8 is decoded in its code page through codepage and encoding_rs, with no byte-order
  mark sniffing; a code page they don't know is decoded lossily as windows-1252, with a warning.
  codepage-strings and the `.msg` named-property reader are gone.

### Known limits

- In a `.pst`, an embedded message has no content: outlook-pst 1.2.0 can't open one.
- No class-specific fields.
- TNEF and opaque S/MIME parts are not read.
- ANSI stores are read but untested: no ANSI `.pst` is among the fixtures.
- An embedded message in a `.msg`, an `.eml`, or an mbox is read to 16 levels of nesting.
- Peak memory is a small multiple of the largest single attachment, or of the file for an
  `.eml`.
- The static musl binary takes 1.7 to 2.3 times a glibc build's time, as measured in the spike's
  finding (spike-ai-pipeline-mail v0.3.1, `docs/findings/mail-cli.md`).
- Linux alone, x64 and arm64.

[Unreleased]: https://github.com/standards-lab/docproc/compare/tools/mail/v0.2.1...HEAD
[v0.2.1]: https://github.com/standards-lab/docproc/compare/tools/mail/v0.2.0...tools/mail/v0.2.1
[v0.2.0]: https://github.com/standards-lab/docproc/compare/tools/mail/v0.1.4...tools/mail/v0.2.0
[v0.1.4]: https://github.com/standards-lab/docproc/compare/tools/mail/v0.1.3...tools/mail/v0.1.4
[v0.1.3]: https://github.com/standards-lab/docproc/compare/tools/mail/v0.1.2...tools/mail/v0.1.3
[v0.1.2]: https://github.com/standards-lab/docproc/compare/tools/mail/v0.1.1...tools/mail/v0.1.2
[v0.1.1]: https://github.com/standards-lab/docproc/compare/tools/mail/v0.1.0...tools/mail/v0.1.1
[v0.1.0]: https://github.com/standards-lab/docproc/releases/tag/tools/mail/v0.1.0
