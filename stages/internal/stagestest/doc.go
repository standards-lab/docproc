// Package stagestest holds the stand-ins and dispatch helpers that the stages package's tests and
// the adapter package's tests share: the stand-in of every program a stage runs, each over the
// settings its link carries, the stand-in stages built over them, and the helpers that dispatch a
// file and gather each part's events. It builds untagged but for the stand-ins, which build on
// Linux as the tests that run them do, and no released file imports it.
//
// Its exported identifiers:
//
//   - [Programs] returns the stand-ins a TestMain passes tooltest.Main.
//   - [GSSettings], [PDFToTextSettings], [PDFInfoSettings], [FFSettings], [PictureSettings],
//     [RsvgSettings], [SevenZipSettings], and [EnvelopeSettings] are the stand-ins' settings.
//   - [MediaPattern] returns the frame pattern of a stand-in ffmpeg's run.
//   - [StandinEXIF] returns an EXIF reader over a stand-in magick.
//   - [PictureListing] is a stand-in magick's format listing.
//   - [StandinPictureStage], [PictureStageOver], and [StandinOfficeStage] return stages over
//     stand-ins.
//   - [Input] writes a file to dispatch; [DispatchAll] dispatches one and [Collect] gathers a
//     sequence of events, each into its part's [Dispatched].
//   - [BuiltSet] builds the stages over the programs on PATH.
package stagestest
