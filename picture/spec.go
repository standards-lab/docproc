package picture

import (
	"regexp"

	"github.com/standards-lab/docproc/tool"
)

// MagickMinimum is the oldest ImageMagick the package accepts: 7.1.
const MagickMinimum = "7.1"

// MagickSpec declares ImageMagick's magick, minimum 7.1, for either runner's constructor.
// magick -version prints "Version: ImageMagick 7.1.2-34 Q16-HDRI ...", and the pattern takes the
// dotted part before the patch level. A caller that needs another program path or a KillAfter
// period sets them on the Spec returned.
func MagickSpec() tool.Spec {
	return tool.Spec{
		Program:        "magick",
		VersionArgs:    []string{"-version"},
		VersionPattern: regexp.MustCompile(`Version: ImageMagick (\d+(?:\.\d+)*)`),
		Minimum:        MagickMinimum,
	}
}

// LibreOfficeMinimum is the oldest LibreOffice the package accepts: 24.2, the release Ubuntu
// 24.04 LTS ships, the oldest in a current long-term distribution. The Draw PNG export the
// metafiles' conversion names, and the legacy import and OOXML export filters the office
// package's conversion names, are far older; the integration tier runs the default image's
// release.
const LibreOfficeMinimum = "24.2"

// LibreOfficeImage is the default image soffice runs in through the container runner:
// Gotenberg's LibreOffice image, pinned by its exact tag and its multi-arch index digest. soffice
// runs in it under the runner's full lockdown, with no relaxation, so
// tool.Image{Ref: LibreOfficeImage} is the whole of it. A caller may run another image, or soffice
// on the host through the exec runner.
const LibreOfficeImage = "gotenberg/gotenberg:9.11.1-libreoffice@sha256:" +
	"e33b622c3bdea412eed6790d4e9cf0c63aa356157703409f9052a6b11ca6e08f"

// LibreOfficeSpec declares LibreOffice's soffice, minimum 24.2, for either runner's constructor;
// the container runner makes it the entrypoint in place of the image's own. soffice --version
// prints a line such as "LibreOffice 26.8.2.2 680(Build:2)", after any warnings of its desktop
// libraries on stderr, and the pattern takes the dotted numbers after the name. A caller that needs
// another program path or a KillAfter period sets them on the Spec returned.
func LibreOfficeSpec() tool.Spec {
	return tool.Spec{
		Program:        "soffice",
		VersionArgs:    []string{"--version"},
		VersionPattern: regexp.MustCompile(`LibreOffice (\d+(?:\.\d+)*)`),
		Minimum:        LibreOfficeMinimum,
	}
}

// RsvgConvertMinimum is the oldest librsvg the package accepts: 2.58, the release Ubuntu 24.04 LTS
// ships, the oldest in a current long-term distribution, and after 2.56.3, which fixed
// CVE-2023-38633, a path traversal in the URL resolver that let an SVG's reference read a file
// outside its directory. The options the SVG conversion names are far older; Debian 13 ships 2.60.
const RsvgConvertMinimum = "2.58"

// RsvgConvertSpec declares librsvg's rsvg-convert, minimum 2.58, for either runner's constructor.
// rsvg-convert --version prints "rsvg-convert version 2.60.0", and the pattern takes the dotted
// numbers after it. A caller that needs another program path or a KillAfter period sets them on
// the Spec returned.
func RsvgConvertSpec() tool.Spec {
	return tool.Spec{
		Program:        "rsvg-convert",
		VersionArgs:    []string{"--version"},
		VersionPattern: regexp.MustCompile(`rsvg-convert version (\d+(?:\.\d+)*)`),
		Minimum:        RsvgConvertMinimum,
	}
}
