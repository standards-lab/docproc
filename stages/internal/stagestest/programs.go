//go:build linux

package stagestest

import (
	"github.com/standards-lab/docproc/email"
	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/office"
	"github.com/standards-lab/docproc/onenote"
)

// Programs returns the stand-ins a test package's TestMain passes [tooltest.Main], one for each
// program the stages run.
func Programs() map[string]tooltest.Program {
	return map[string]tooltest.Program{
		"gs":              gsStandin,
		"qpdf":            qpdfStandin,
		"pdfdetach":       pdfdetachStandin,
		"pdftotext":       pdftotextStandin,
		"pdfinfo":         pdfinfoStandin,
		"ffmpeg":          ffmpegStandin,
		"ffprobe":         ffprobeStandin,
		"magick":          pictureStandin,
		"soffice":         sofficeStandin,
		"rsvg-convert":    rsvgStandin,
		"7zz":             sevenZipStandin,
		"docproc-onenote": envelopeStandin(onenote.OneNoteMinimum),
		"docproc-ooxml":   envelopeStandin(office.OfficeMinimum),
		"docproc-mail":    envelopeStandin(email.MailMinimum),
	}
}
