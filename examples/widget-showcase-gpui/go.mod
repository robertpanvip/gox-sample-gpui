module github.com/robertpanvip/gox-widget-showcase-gpui

go 1.27.2

require (
	github.com/robertpanvip/gox-backend-gpui v0.0.0
	github.com/robertpanvip/gox-core v0.0.0
)

replace github.com/robertpanvip/gox-core => ../../../gox-core

replace github.com/robertpanvip/gox-backend-gpui => ../../../gox-backend-gpui/go
