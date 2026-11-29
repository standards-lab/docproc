// Package settings holds a run's settings as one flat JSON object, on the standard library and
// this module's own packages alone: the run bounds a host passes stages.Build in its Options,
// the dispatch.Limits and the release and output-writes bounds it passes dispatch.New in its
// Config, and the PDF, video, ImageMagick, and audio bounds of the stages' requests. Each key is
// named for the DOCPROC_ variable cmd/docproc reads it from, without the prefix and in snake case,
// but soffice_memory, which cmd/docproc, running soffice in its container, doesn't read.
//
// [Decode] reads the settings from JSON and validates them in one step; [Settings.Validate]
// validates settings a Go caller built, each unset key nil, set with new, such as new(int64(0)).
// The library sets no bound of its own, so every key but five is required, and zero is no bound:
// a required key left unset is refused, every such key named in one error.
//
//	key              JSON                   field                                required
//	tool_memory      whole bytes            stages.Options.Memory                yes
//	soffice_memory   whole bytes            stages.Options.LibreOfficeMemory     no, tool_memory
//	unit_timeout     duration               stages.Options.Timeout               yes
//	stream_idle      duration               stages.Options.Idle                  yes
//	max_parts        whole number           dispatch.Limits.Parts                yes
//	max_bytes        whole bytes            dispatch.Limits.Bytes                yes
//	max_depth        whole number           dispatch.Limits.Depth                yes
//	bomb_ratio       number                 inspect.Options.BombRatio            yes
//	bomb_size        whole bytes            inspect.Options.BombSize             yes
//	archive_entries  whole number           inspect.Options.Entries              yes
//	claim_release    duration               dispatch.Config.Release              yes
//	concurrency      whole number, from 1   stages.Options.Concurrency           no, 1
//	pdf_dpi          whole number, from 1   document.ImagesRequest.DPI           no, document.DefaultDPI
//	pdf_text         boolean                document.ImagesRequest.Text          yes
//	pdf_max_pixels   whole number           document.ImagesRequest.MaxPixels     yes
//	frame_max_side   whole number           media.Request.MaxSide                yes
//	magick_area      whole number           picture.Limits.Area                  yes
//	magick_memory    whole bytes            picture.Limits.Memory                yes
//	magick_map       whole bytes            picture.Limits.Map                   yes
//	magick_disk      whole bytes            picture.Limits.Disk                  yes
//	audio_limit      duration, over 4s      audio.Request.Limit                  no, audio.DefaultWindowLimit
//	output_writes    whole number, from 1   dispatch.Config.Puts                 no, 1
//
// A duration is a Go duration string, such as "90s" or "10m", as time.ParseDuration reads it; a
// number in its place is refused. Every value is zero or more, and bomb_ratio and bomb_size are
// both zero, for no bomb rule, or both above it. An optional key, unset, takes the default the
// table names: document.DefaultDPI, 150 DPI, and audio.DefaultWindowLimit, 30s; set, it is at least
// 1, or for audio_limit over twice audio.DefaultOverlap, 4s, the shortest window the audio cutter
// takes. soffice_memory, unset, takes tool_memory's value, so soffice runs under the bound the host
// already chose for every tool; set, it is zero or more, soffice's own bound when
// stages.Options.LibreOfficeExec runs it through the exec runner. A refusal names its key and wraps
// [ErrRequest], as does input that isn't one JSON object, an unknown key, and a value of the wrong
// JSON type; a refused value is a [KeyError].
//
// [Settings.Assemble] validates the settings and assembles them into a [Run], in the shapes the
// library takes them: the stages.Options a host passes stages.Build, each field the table names
// set and every other option the zero value, the host's own, such as Exclude and Env; and the
// dispatch.Limits, Release, and OutputWrites, as Puts, it passes dispatch.New in its Config. An
// optional key left unset assembles to its default.
//
// Its exported identifiers:
//
//   - [Settings] holds a run's settings, one pointer field per key, nil when unset;
//     [Settings.Validate] refuses settings a run can't take.
//   - [Decode] reads settings from JSON and validates them.
//   - [Run] is settings in the library's shapes; [Settings.Assemble] validates settings and
//     returns their Run.
//   - [ErrRequest] is refused settings' cause; [KeyError] is the refusal of the values of the
//     keys it names, so a host names its own source for each key.
package settings
