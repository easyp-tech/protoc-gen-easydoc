package main

import (
	"path/filepath"
	"strings"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/easyp-tech/protoc-gen-easydoc/internal/renderer"
)

func main() {
	protogen.Options{}.Run(func(gp *protogen.Plugin) error {
		gp.SupportedFeatures = uint64(pluginpb.CodeGeneratorResponse_FEATURE_PROTO3_OPTIONAL)

		// Parse parameters manually from raw parameter string
		// Format: "key1=value1,key2=value2"
		formats := "html"
		paths := ""

		param := gp.Request.GetParameter()
		if param != "" {
			for _, p := range strings.Split(param, ",") {
				parts := strings.SplitN(p, "=", 2)
				if len(parts) != 2 {
					continue
				}
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])

				switch key {
				case "formats":
					formats = value
				case "paths":
					paths = value
				}
			}
		}

		// Collect enabled formats
		outputFormats := strings.Split(formats, "|")

		// Default to html if no formats specified
		if len(outputFormats) == 0 {
			outputFormats = []string{"html"}
		}

		sourceRelative := paths == "source_relative"

		for _, name := range gp.Request.FileToGenerate {
			f := gp.FilesByPath[name]

			// Build documentation model once
			doc := renderer.BuildDocumentation(f, gp)

			// Determine base path based on paths option
			var basePath string
			if sourceRelative {
				// Use only the filename without directory
				basePath = strings.TrimSuffix(filepath.Base(name), ".proto")
			} else {
				// Use full path (default behavior)
				basePath = strings.TrimSuffix(name, ".proto")
			}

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
