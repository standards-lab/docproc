package route

import "io"

const (
	textPlain   = "text/plain"
	octetStream = "application/octet-stream"
	zipType     = "application/zip"
)

var kindTypes = map[Kind]string{
	PDF:         "application/pdf",
	PNG:         "image/png",
	JPEG:        "image/jpeg",
	GIF:         "image/gif",
	BMP:         "image/bmp",
	TIFF:        "image/tiff",
	EMF:         "image/emf",
	WMF:         "image/wmf",
	SVG:         "image/svg+xml",
	WebP:        "image/webp",
	AVIF:        "image/avif",
	ZIP:         zipType,
	OLE2:        "application/x-ole-storage",
	ODF:         zipType,
	RTF:         "application/rtf",
	WordPerfect: "application/vnd.wordperfect",
	PST:         "application/vnd.ms-outlook-pst",
	OST:         "application/vnd.ms-outlook-pst",
	Mbox:        "application/mbox",
	OneStore:    "application/onenote",
	MSCF:        "application/vnd.ms-cab-compressed",
	WAV:         "audio/wav",
	FLAC:        "audio/flac",
	MP3:         "audio/mpeg",
	Ogg:         "audio/ogg",
	M4A:         "audio/mp4",
	MP4:         "video/mp4",
	MKV:         "video/x-matroska",
	WebM:        "video/webm",
	AVI:         "video/x-msvideo",
	MPEGPS:      "video/mpeg",
	OggVideo:    "video/ogg",
	Gzip:        "application/gzip",
	Zstd:        "application/zstd",
	SevenZip:    "application/x-7z-compressed",
	Tar:         "application/x-tar",
	RAR4:        "application/vnd.rar",
	RAR5:        "application/vnd.rar",
	XZ:          "application/x-xz",
	Bzip2:       "application/x-bzip2",
	PE:          "application/vnd.microsoft.portable-executable",
	ELF:         "application/x-executable",
	MachO:       "application/x-mach-binary",
	Shebang:     textPlain,
	UTF8BOM:     textPlain,
	UTF16BOM:    textPlain,
	UTF32BOM:    textPlain,
}

var heifTypes = map[string]string{
	"heic": "image/heic", "heix": "image/heic", "heim": "image/heic", "heis": "image/heic",
	"hevc": "image/heic-sequence", "hevx": "image/heic-sequence",
	"heif": "image/heif", "mif1": "image/heif", "miaf": "image/heif",
	"msf1": "image/heif-sequence",
}

var textTypes = map[string]string{
	".md":       "text/markdown",
	".markdown": "text/markdown",
	".csv":      "text/csv",
	".tsv":      "text/tab-separated-values",
	".html":     "text/html",
	".htm":      "text/html",
	".xml":      "application/xml",
	".json":     "application/json",
	".yaml":     "application/yaml",
	".yml":      "application/yaml",
	".css":      "text/css",
	".js":       "text/javascript",
	".mjs":      "text/javascript",
	".ics":      "text/calendar",
	".vcf":      "text/vcard",
}

var zipTypes = map[string]string{
	".zip": zipType,
	".odt": "application/vnd.oasis.opendocument.text",
	".ods": "application/vnd.oasis.opendocument.spreadsheet",
	".odp": "application/vnd.oasis.opendocument.presentation",
	".odg": "application/vnd.oasis.opendocument.graphics",
}

var legacyTypes = map[string]string{
	"docx": "application/msword",
	"xlsx": "application/vnd.ms-excel",
	"pptx": "application/vnd.ms-powerpoint",
}

const outlookType = "application/vnd.ms-outlook"

// MediaType returns the media type of content r holds, size bytes, whose first bytes are head,
// at most [HeadLen] of them, as [At] routes it, taking At's inputs, so a media type and a route
// come from one reading of the content. Within a ZIP, an ODF package, or an OLE2 compound file,
// name's extension, by [Ext], decides first: an OOXML type for an extension [OOXMLExtension]
// reports; an OpenDocument type for .odt, .ods, .odp, or .odg, and application/zip for .zip,
// within a ZIP or an ODF package; and, within an OLE2 compound file, a legacy office type for an
// extension [LegacyTarget] converts, application/msword, application/vnd.ms-excel, or
// application/vnd.ms-powerpoint, or application/vnd.ms-outlook for .msg. Otherwise the [Kind]
// head's signature names decides, such as application/pdf for a [PDF], application/zip for a ZIP
// or an ODF package, application/x-ole-storage for an OLE2 compound file, application/mbox for an
// mbox, and text/plain for a script or a byte order mark. A [HEIC] takes its type from its ftyp
// box's major brand: image/heic for heic, heix, heim, or heis; image/heic-sequence for hevc or
// hevx; image/heif for heif, mif1, or miaf; and image/heif-sequence for msf1. Content of no
// signature takes the route At gives it, with name and mimeType: message/rfc822 for [Nested];
// application/octet-stream for any route but [Text], whatever its name; and, for Text, a type by
// the name's extension, text/markdown for .md or .markdown, text/csv for .csv,
// text/tab-separated-values for .tsv, text/html for .html or .htm, application/xml for .xml,
// application/json for .json, application/yaml for .yaml or .yml, text/css for .css,
// text/javascript for .js or .mjs, text/calendar for .ics, and text/vcard for .vcf, or text/plain
// for any other. It returns an error only for r's own.
func MediaType(r io.ReaderAt, size int64, head []byte, name, mimeType string) (string, error) {
	head = head[:min(len(head), HeadLen)]
	kind := Identify(head)
	if t := containerType(kind, Ext(name)); t != "" {
		return t, nil
	}
	if kind == HEIC {
		major, _ := majorBrand(head)
		return heifTypes[major], nil
	}
	if t, ok := kindTypes[kind]; ok {
		return t, nil
	}
	routed, _, err := At(r, size, head, name, mimeType)
	if err != nil {
		return "", err
	}
	switch routed {
	case Text:
		if t, ok := textTypes[Ext(name)]; ok {
			return t, nil
		}
		return textPlain, nil
	case Nested:
		return "message/rfc822", nil
	}
	return octetStream, nil
}

func containerType(kind Kind, ext string) string {
	switch kind {
	case ZIP, ODF:
		if t, ok := ooxmlTypes[ext]; ok {
			return t
		}
		return zipTypes[ext]
	case OLE2:
		if t, ok := ooxmlTypes[ext]; ok {
			return t
		}
		if ext == ".msg" {
			return outlookType
		}
		return legacyTypes[LegacyTarget(ext)]
	}
	return ""
}
