package main

import (
	"flag"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/easyp-tech/protoc-gen-easydoc/internal/renderer"
)

func main() {
	var flags flag.FlagSet

	// Separate boolean flags for each format
	formatsFlag := flags.String("formats", "html", "formats of outputs")

	protogen.Options{
		ParamFunc: flags.Set,
	}.Run(func(gp *protogen.Plugin) error {
		gp.SupportedFeatures = uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)

		// Collect enabled formats
		 outputFormats := strings.Split(*formatsFlag, "|")

		// Default to json if no formats specified
		if len(outputFormats) == 0 {
			outputFormats = []string{"json"}
		}

		for _, name := range gp.Request.FileToGenerate {
			f := gp.FilesByPath[name]

			// Build documentation model once
			doc := renderer.BuildDocumentation(f, gp)
			basePath := strings.TrimSuffix(name, ".proto")

			// Generate requested formats
			for _, format := range outputFormats {
				switch format {
				case "json":
					gf := gp.NewGeneratedFile(basePath+".json", "")
					if err := renderer.RenderJSON(gf, doc); err != nil {
						gf.Skip()
						gp.Error(err)
					}
				case "html":
					gf := gp.NewGeneratedFile(basePath+".html", "")
					if err := renderer.RenderHTML(gf, doc); err != nil {
						gf.Skip()
						gp.Error(err)
					}
				case "md":
					gf := gp.NewGeneratedFile(basePath+".md", "")
					if err := renderer.RenderMarkdown(gf, doc); err != nil {
						gf.Skip()
						gp.Error(err)
					}
				}
			}
		}

		return nil
	})
}
