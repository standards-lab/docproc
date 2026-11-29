module github.com/standards-lab/docproc/cmd/docproc

go 1.27.4

require (
	github.com/standards-lab/docproc v0.10.0
	github.com/standards-lab/go-cli-sdk v0.4.0
	github.com/standards-lab/go-core v0.14.0
	golang.org/x/sys v0.50.0
)

require golang.org/x/text v0.44.0 // indirect

replace github.com/standards-lab/docproc => ../..
