# bunrei

Bunrei, the data-intelligence capstone's processing service, runs docinfer's jobs over docproc's
dispatcher, stages, and stores, which it wires, and builds the go-ai clients docinfer calls. The
capstone root's notes hold its contracts; this note holds what Bunrei keeps to itself: its input,
its jobs and their fencing, its tools and routes, and its state
(`standards-lab/context/data-intelligence.md`, "Design").

## Queries and Commands

The capstone root's [`protocol`](https://github.com/JaimeStill/capstone-data-intelligence/blob/main/context/protocol.md) note holds Bunrei's Queries and Commands, the
`client` module's types, the profiles, and the three optional extracts, and its [`upload`](https://github.com/JaimeStill/capstone-data-intelligence/blob/main/context/upload.md)
note the resumable upload, which go-web-sdk's handler, mounted by Bunrei, serves; CompleteUpload
is Bunrei's one upload Command. Every Command that changes a job appends one event to the job's
subject under the expected-last-subject-sequence check, which is its transaction.

- **Input.** A job's input is durable past the work queue's `MaxDeliver` deliveries, staged in
  blob storage at `input/ab/<sha256>`: `dispatch.Input`'s `Reader` is blob storage's and its
  `SHA256` the declared one, checked once by the dispatcher's spool ([`docs/api.md`](../docs/api.md),
  "Input from a stream, or a path"); a mismatch fails the job at once.
- **A job** is one input, the unit of retry (data-intelligence.md, "Distribution"), its ID a UUIDv7.
  The work queue extends the job's delivery while it runs. The replica runs `job.Runner.Run` with
  `docinfer.Options.Final` from `messaging.Worker.Final`, true on the last delivery, and on a
  redelivery resumes a store from its last checkpoint (docinfer's `job` package doc).
- **A dead last delivery.** The work queue dead-letters a job past `MaxDeliver` without running
  the handler. Bunrei's dead-letter worker takes it from `bunrei.work.dead` and appends `failed`,
  and parks its own dead letters on `bunrei.work.dead.parked`; both subjects are on BUNREI_WORK.
- **Fencing.** `CancelJob` appends `cancel_requested`. The running replica follows its subject
  through `Journal.Follow`, headers only, and ends the job's context on a `cancel_requested`, after
  which only `cancelled` follows, or on a `started` newer than its own, after which it appends
  nothing. A refused append reads the subject's tail and acts on either alike.
- **The profile** resolves to a `docinfer.Pipeline`, one per profile, and sets the vision prompt
  and sampling. Its prompts are defaults: an active override replaces a stage's instructions at
  each attempt's start (Bunrei's
  [`docs/prompt-overrides.md`](https://github.com/JaimeStill/capstone-bunrei/blob/main/docs/prompt-overrides.md)).

## Tools and routes

Bunrei wires docproc's `stages` and `dispatch` from a `settings.Run` assembled from its `docproc`
block, as `cmd/docproc` does, and its dispatcher works under `work_dir`, one volume per replica that
the deployment mounts. Bunrei's service image holds every tool docproc's routes run, and Bunrei
builds its stages with `stages.Options.LibreOfficeExec` set, so every tool, soffice included, runs
through the exec runner. soffice runs under the `soffice_memory` settings key's bound, every other
tool under `tool_memory`'s. rsvg-convert renders SVG, from Debian's librsvg2-bin. Startup requires
every route not in Bunrei's `jobs.exclude` and refuses to run while one has no processor, naming its
stage row's reason. Bunrei's
[`docs/image.md`](https://github.com/JaimeStill/capstone-bunrei/blob/main/docs/image.md) describes
the image.

## State and subjects

Bunrei holds only its jobs, its uploads and submissions, and each job's event stream. docproc's
index and content store and docinfer's cache are facets of its internal state, wired at its
composition root.

```text
blob storage     input/ab/<sha256>           a job's staged input, through docproc/storage
                 upload/<upload>/<offset>/<append id>
                                             an upload's chunks
                 content/ab/<sha256>         docproc's Content, through docproc/storage
PostgreSQL       Bunrei's upload and submission tables
                 docproc's index             through docproc/postgres
                 docinfer's Cache            through docinfer/postgres
                 go-messaging's outbox and inbox, for Bunrei's events other than a job's
JetStream        BUNREI_WORK                bunrei.work: work-queue retention, one message
(file storage)                               per job, {"job"}; its dead letters on
                                             bunrei.work.dead and bunrei.work.dead.parked
                 BUNREI_JOBS                bunrei.job.<job>: every event of one job, on its
                                             own subject; limits retention
```

BUNREI_JOBS keeps a job's events 30 days, and BUNREI_WORK has no max age. Bunrei's sweeper
deletes the rest past their ages: blobs by prefix, `content/` at 67 days (a put rewrites one older
than 7), `input/` at 30, and `upload/` at twice the 24-hour upload lifetime; docproc's index
entries at 30; outbox and inbox rows at 7 (Bunrei's
[`docs/configuration.md`](https://github.com/JaimeStill/capstone-bunrei/blob/main/docs/configuration.md)).
Each job's events go on one subject of its own, so the job has a gap-free sequence the sequence
check guards; the subjects share one stream, leaving no streams to reap.
`standards-lab/context/messaging.md`'s conventions govern committed mutations, not a job's progress
stream. The browser never subscribes: Mikoshi relays its own stream (data-intelligence.md,
"Browser").

## Events

The root's [`events`](https://github.com/JaimeStill/capstone-data-intelligence/blob/main/context/events.md) note holds Bunrei's events: the envelope, the lineage and
`layer` extensions, the gap-free `jobsequence`, the event table, the result batches with their cap,
a Bunrei setting, and the manifest.

## Requests to go-messaging

Bunrei needs these of go-messaging's NATS provider (data-intelligence.md), which meets each:

- A publish on a subject the caller names: v0.4.0's `messaging.Journal`, a guarded append and a
  bounded read.
- A work-queue delivery its handler extends while it runs: v0.5.0's work queue.
- A durable consumer filtered by subject, the CloudEvents `jobsequence` extension carried, and
  events delivered in order within a delivery group: the Journal's per-subject `Read` and `Follow`.

## Assumptions

- Assumes one `docinfer.Bounds` per replica, shared by its pipelines, one per profile.
- Assumes Bunrei speaks Chat Completions to the gateway, its consumer key the bearer token.
- Assumes the consumer stores chunks by their identity, so a batch a redelivered job repeats changes
  nothing (the `chunks` task).
