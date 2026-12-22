module opencp3

go 1.24

require (
	github.com/fogleman/gg v0.0.0
	github.com/golang/freetype v0.0.0
	golang.org/x/image v0.0.0
)

replace github.com/fogleman/gg => ./third/gg

replace github.com/golang/freetype => ./third/freetype

replace golang.org/x/image => ./third/image
