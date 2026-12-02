package route_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/standards-lab/docproc/route"
)

func mediaType(t *testing.T, content, name, mimeType string) string {
	t.Helper()
	head := []byte(content[:min(len(content), route.HeadLen)])
	got, err := route.MediaType(strings.NewReader(content), int64(len(content)), head, name, mimeType)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestMediaTypeKinds(t *testing.T) {
	cases := []struct {
		name, content, want string
	}{
		{"pdf", pdfBytes, "application/pdf"},
		{"png", pngBytes, "image/png"},
		{"jpeg", jpegBytes, "image/jpeg"},
		{"gif", gif89, "image/gif"},
		{"bmp", bmp(40), "image/bmp"},
		{"tiff", tiffLE, "image/tiff"},
		{"emf", emf(1, " EMF"), "image/emf"},
		{"wmf", wmfPlace, "image/wmf"},
		{"svg", svgPlain, "image/svg+xml"},
		{"heic", ftyp("heic", "mif1", "heic"), "image/heic"},
		{"webp", riffForm("WEBP"), "image/webp"},
		{"avif", ftyp("avif", "avif", "mif1", "miaf"), "image/avif"},
		{"zip", zipOf(t, "notes.txt"), "application/zip"},
		{"ole2", ole2Bytes, "application/x-ole-storage"},
		{"odf", odfText, "application/zip"},
		{"rtf", `{\rtf1\ansi`, "application/rtf"},
		{"wordperfect", wordPerfect, "application/vnd.wordperfect"},
		{"pst", pstHeader("SM"), "application/vnd.ms-outlook-pst"},
		{"ost", pstHeader("SO"), "application/vnd.ms-outlook-pst"},
		{"mbox", mboxBytes, "application/mbox"},
		{"onestore", oneSection, "application/onenote"},
		{"cabinet", mscf, "application/vnd.ms-cab-compressed"},
		{"wav", riffForm("WAVE"), "audio/wav"},
		{"flac", "fLaC\x00\x00\x00\x22", "audio/flac"},
		{"mp3", "ID3\x04\x00\x00\x00\x00\x00\x22", "audio/mpeg"},
		{"ogg", oggPage(oggBOS, vorbisPacket), "audio/ogg"},
		{"m4a", ftyp("M4A ", "M4A ", "isom"), "audio/mp4"},
		{"mp4", ftyp("isom", "isom", "iso2", "avc1", "mp41"), "video/mp4"},
		{"matroska", ebml("matroska"), "video/x-matroska"},
		{"webm", ebml("webm"), "video/webm"},
		{"avi", riffForm("AVI "), "video/x-msvideo"},
		{"mpeg program stream", "\x00\x00\x01\xba\x44\x00\x04\x00\x04\x01\x01\x89\xc3\xf8", "video/mpeg"},
		{"ogg video", oggPage(oggBOS, theoraPacket), "video/ogg"},
		{"gzip", "\x1f\x8b\x08\x00", "application/gzip"},
		{"zstd", "\x28\xb5\x2f\xfd\x04", "application/zstd"},
		{"7z", "7z\xbc\xaf\x27\x1c\x00\x04", "application/x-7z-compressed"},
		{"tar", tarHeader("a.txt", "ustar\x0000"), "application/x-tar"},
		{"rar4", rar4(0), "application/vnd.rar"},
		{"rar5", rar5(0x03, 0x01, 0x00, 0x00), "application/vnd.rar"},
		{"xz", "\xfd7zXZ\x00\x00\x04\xe6\xd6\xb4\x46", "application/x-xz"},
		{"bzip2", "BZh91AY&SY\x8a\x1b", "application/x-bzip2"},
		{"pe", peBytes, "application/vnd.microsoft.portable-executable"},
		{"elf", "\x7fELF\x02\x01\x01", "application/x-executable"},
		{"mach-o", "\xfe\xed\xfa\xcf\x00", "application/x-mach-binary"},
		{"shebang", "#!/bin/sh\necho hi\n", "text/plain"},
		{"utf-8 bom", "\xef\xbb\xbfwords", "text/plain"},
		{"utf-16 bom", utf16LE("words"), "text/plain"},
		{"utf-32 bom", "\xff\xfe\x00\x00w\x00\x00\x00", "text/plain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := mediaType(t, c.content, "upload.bin", ""); got != c.want {
				t.Errorf("MediaType = %q, want %q", got, c.want)
			}
		})
	}
}

func TestMediaTypeContainers(t *testing.T) {
	ooxml := zipOf(t, "[Content_Types].xml", "word/document.xml")
	plain := zipOf(t, "notes.txt")
	cases := []struct {
		name, content, filename, want string
	}{
		{"zip as .docx", plain, "a.docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
		{"zip as .docm", plain, "a.docm", "application/vnd.ms-word.document.macroEnabled.12"},
		{"zip as .dotx", plain, "a.dotx", "application/vnd.openxmlformats-officedocument.wordprocessingml.template"},
		{"zip as .dotm", plain, "a.dotm", "application/vnd.ms-word.template.macroEnabled.12"},
		{"zip as .XLSX", plain, "A.XLSX", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
		{"zip as .xlsm", plain, "a.xlsm", "application/vnd.ms-excel.sheet.macroEnabled.12"},
		{"zip as .xltx", plain, "a.xltx", "application/vnd.openxmlformats-officedocument.spreadsheetml.template"},
		{"zip as .xltm", plain, "a.xltm", "application/vnd.ms-excel.template.macroEnabled.12"},
		{"zip as .xlsb", plain, "a.xlsb", "application/vnd.ms-excel.sheet.binary.macroEnabled.12"},
		{"zip as .pptx", plain, "a.pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation"},
		{"zip as .pptm", plain, "a.pptm", "application/vnd.ms-powerpoint.presentation.macroEnabled.12"},
		{"zip as .potx", plain, "a.potx", "application/vnd.openxmlformats-officedocument.presentationml.template"},
		{"zip as .potm", plain, "a.potm", "application/vnd.ms-powerpoint.template.macroEnabled.12"},
		{"zip as .ppsx", plain, "a.ppsx", "application/vnd.openxmlformats-officedocument.presentationml.slideshow"},
		{"ooxml package as .zip", ooxml, "a.zip", "application/zip"},
		{"ooxml package unnamed", ooxml, "", "application/zip"},
		{"zip as .odt", plain, "a.odt", "application/vnd.oasis.opendocument.text"},

		{"odf as .odt", odfText, "a.odt", "application/vnd.oasis.opendocument.text"},
		{"odf as .ods", odfText, "a.ods", "application/vnd.oasis.opendocument.spreadsheet"},
		{"odf as .odp", odfText, "a.odp", "application/vnd.oasis.opendocument.presentation"},
		{"odf as .odg", odfText, "a.odg", "application/vnd.oasis.opendocument.graphics"},
		{"odf as .docx", odfText, "a.docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
		{"odf as .zip", odfText, "a.zip", "application/zip"},

		{"ole2 as .doc", ole2Bytes, "a.doc", "application/msword"},
		{"ole2 as .dot", ole2Bytes, "a.dot", "application/msword"},
		{"ole2 as .xls", ole2Bytes, "a.xls", "application/vnd.ms-excel"},
		{"ole2 as .xlt", ole2Bytes, "a.xlt", "application/vnd.ms-excel"},
		{"ole2 as .ppt", ole2Bytes, "a.ppt", "application/vnd.ms-powerpoint"},
		{"ole2 as .pps", ole2Bytes, "a.pps", "application/vnd.ms-powerpoint"},
		{"ole2 as .POT", ole2Bytes, "a.POT", "application/vnd.ms-powerpoint"},
		{"ole2 as .msg", ole2Bytes, "a.msg", "application/vnd.ms-outlook"},
		{"ole2 as .docx", ole2Bytes, "a.docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
		{"ole2 as .xlsb", ole2Bytes, "a.xlsb", "application/vnd.ms-excel.sheet.binary.macroEnabled.12"},
		{"ole2 as .zip", ole2Bytes, "a.zip", "application/x-ole-storage"},
		{"ole2 as .odt", ole2Bytes, "a.odt", "application/x-ole-storage"},

		{"pdf as .doc", pdfBytes, "a.doc", "application/pdf"},
		{"gzip as .zip", "\x1f\x8b\x08\x00", "a.zip", "application/gzip"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := mediaType(t, c.content, c.filename, ""); got != c.want {
				t.Errorf("MediaType = %q, want %q", got, c.want)
			}
		})
	}
}

func TestMediaTypeFallBack(t *testing.T) {
	const (
		message = "From: ann@example.org\r\nDate: Mon, 12 Jan 2026 10:00:00 +0000\r\n\r\nbody"
		shaped  = "From: ann@example.org\r\nSubject: x\r\n\r\nbody"
	)
	cases := []struct {
		name, content, filename, mime, want string
	}{
		{"text", "the minutes of the meeting\n", "minutes.txt", "", "text/plain"},
		{"text named .pdf", "the minutes of the meeting\n", "minutes.pdf", "", "text/plain"},
		{"a message by its header", message, "note.txt", "", "message/rfc822"},
		{"a message by its .eml extension", shaped, "a.eml", "", "message/rfc822"},
		{"a message by its stored type", shaped, "fwd", "message/rfc822", "message/rfc822"},
		{"named .eml, not header-shaped", "Dear Bob,\nhello\n", "a.eml", "", "text/plain"},
		{"named .eml, not header-shaped, a nul", "Dear Bob,\x00hello\n", "a.eml", "", "application/octet-stream"},
		{"a nul", "\x00\x01opaque", "sample.bin", "", "application/octet-stream"},
		{"a nul stored as audio", "\x00\x01opaque", "a.mp3", "audio/mpeg", "application/octet-stream"},
		{"text stored as audio", "the minutes\n", "a.mp3", "audio/mpeg", "text/plain"},
		{"empty", "", "", "", "text/plain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := mediaType(t, c.content, c.filename, c.mime); got != c.want {
				t.Errorf("MediaType = %q, want %q", got, c.want)
			}
		})
	}
}

func TestMediaTypeTextByExtension(t *testing.T) {
	const words = "the minutes of the meeting\n"
	cases := []struct {
		name, content, filename, want string
	}{
		{"md", words, "notes.md", "text/markdown"},
		{"markdown", words, "notes.markdown", "text/markdown"},
		{"csv", words, "table.csv", "text/csv"},
		{"tsv", words, "table.tsv", "text/tab-separated-values"},
		{"html", words, "page.html", "text/html"},
		{"htm", words, "page.htm", "text/html"},
		{"xml", words, "feed.xml", "application/xml"},
		{"json", words, "data.json", "application/json"},
		{"yaml", words, "config.yaml", "application/yaml"},
		{"yml", words, "config.yml", "application/yaml"},
		{"css", words, "site.css", "text/css"},
		{"js", words, "app.js", "text/javascript"},
		{"mjs", words, "app.mjs", "text/javascript"},
		{"ics", words, "invite.ics", "text/calendar"},
		{"vcf", words, "card.vcf", "text/vcard"},
		{"uppercase, trailing dot", words, "NOTES.MD.", "text/markdown"},
		{"unknown extension", words, "notes.txt", "text/plain"},
		{"no extension", words, "README", "text/plain"},
		{"not text named .md", "a\x01b\n", "notes.md", "application/octet-stream"},
		{"not text named .json", "a\x01b\n", "data.json", "application/octet-stream"},
		{"utf-8 bom named .md", "\xef\xbb\xbf# notes\n", "notes.md", "text/plain"},
		{"shebang named .js", "#!/usr/bin/env node\nconsole.log(1)\n", "app.js", "text/plain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := mediaType(t, c.content, c.filename, ""); got != c.want {
				t.Errorf("MediaType = %q, want %q", got, c.want)
			}
		})
	}
}

func TestMediaTypeHEIFBrands(t *testing.T) {
	cases := []struct {
		name, content, want string
	}{
		{"heic", ftyp("heic", "mif1", "heic"), "image/heic"},
		{"heix", ftyp("heix", "mif1", "heix"), "image/heic"},
		{"heim", ftyp("heim", "mif1", "heim"), "image/heic"},
		{"heis", ftyp("heis", "mif1", "heis"), "image/heic"},
		{"hevc", ftyp("hevc", "msf1", "hevc"), "image/heic-sequence"},
		{"hevx", ftyp("hevx", "msf1", "hevx"), "image/heic-sequence"},
		{"heif", ftyp("heif", "mif1", "heif"), "image/heif"},
		{"mif1", ftyp("mif1", "mif1", "heic"), "image/heif"},
		{"miaf", ftyp("miaf", "miaf", "mif1"), "image/heif"},
		{"msf1", ftyp("msf1", "msf1", "hevc"), "image/heif-sequence"},
		{"iphone", ftyp("heic", "mif1", "MiHE", "MiPr", "miaf", "MiHB", "heic"), "image/heic"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := mediaType(t, c.content, "IMG_0001.HEIC", ""); got != c.want {
				t.Errorf("MediaType = %q, want %q", got, c.want)
			}
		})
	}
}

type failingReader struct{ err error }

func (f failingReader) ReadAt([]byte, int64) (int, error) { return 0, f.err }

func TestMediaTypeReaderError(t *testing.T) {
	failed := errors.New("read failed")
	head := []byte("the minutes of the meeting\n")
	got, err := route.MediaType(failingReader{failed}, 4096, head, "minutes.txt", "")
	if !errors.Is(err, failed) || got != "" {
		t.Errorf("MediaType = %q, %v; want the reader's error", got, err)
	}
	got, err = route.MediaType(failingReader{failed}, 4096, []byte(pdfBytes), "a.pdf", "")
	if err != nil || got != "application/pdf" {
		t.Errorf("MediaType = %q, %v; want application/pdf without reading past the head", got, err)
	}
}
