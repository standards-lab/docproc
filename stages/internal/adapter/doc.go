// Package adapter holds docproc's stage adapters, each a dispatch.Stage over its format package
// and the tools it requires, and the failure classification they share. stages.Build wires them,
// and this package's tests, in its test directory, drive them through its exported API; nothing
// outside the module reaches them. What each stage yields, the failure table, and the rules this
// package holds once are on the stages package's documentation.
//
// Every stage's constructor but the text stage's takes its Config, panics by name on a nil
// required field, and returns the stage, its identity hashing its request resolved with the
// adapters' version.
//
// Its exported identifiers:
//
//   - [NewDocumentStage] builds a [DocumentStage] from a [DocumentConfig], over a [QPDFReader], a
//     [PDFDetacher], and a [PDFInfoReader].
//   - [NewOfficeStage] builds an [OfficeStage] from an [OfficeConfig]; [OfficeStage.Converter] is
//     its converter.
//   - [NewPictureStage] builds a [PictureStage] from a [PictureConfig]; [PictureStage.Converter] is
//     its converter.
//   - [NewVisionStage] builds a [VisionStage] from a [VisionConfig].
//   - [NewEmailStage] builds an [EmailStage] from an [EmailConfig].
//   - [NewOneNoteStage] builds a [OneNoteStage] from a [OneNoteConfig].
//   - [NewArchiveStage] builds an [ArchiveStage] from an [ArchiveConfig].
//   - [NewAudioStage] builds an [AudioStage] from an [AudioConfig].
//   - [NewVideoStage] builds a [VideoStage] from a [VideoConfig].
//   - [NewTextStage] builds the text stage, which requires no tool.
//   - [Needs] returns the programs each route's stage requires, and [Versions] joins tools'
//     version lines into a stage's Version.
//   - [Classify] reads a failure by the failure table, and [PartErr] turns a part's failure into
//     the error its stage returns.
package adapter
