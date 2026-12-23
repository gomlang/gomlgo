module example.org/app

go 1.26

require (
	example.org/provider v0.0.0
	example.org/shared v0.0.0
)

replace example.org/provider => ../provider

replace example.org/shared => ../shared
