package main

import (
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"regexp"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

var embeddedImage = regexp.MustCompile(`<image\b[^>]*?/>`)
var iconID = regexp.MustCompile(`\bid="([^"]+)"`)

// Mintlify serves standalone SVG with default-src 'none', which blocks even
// data: image children. Publish the renderer's icon geometry as nested SVGs.
// This delivery adapter does not change the library or CLI output contract.
func portableSVG(svg string) (string, error) {
	var firstErr error
	index := 0
	result := embeddedImage.ReplaceAllStringFunc(svg, func(tag string) string {
		if firstErr != nil {
			return tag
		}
		var image struct {
			Attr []xml.Attr `xml:",any,attr"`
		}
		if err := xml.Unmarshal([]byte(tag), &image); err != nil {
			firstErr = err
			return tag
		}
		href := ""
		for _, a := range image.Attr {
			if a.Name.Local == "href" {
				href = a.Value
			}
		}
		const prefix = "data:image/svg+xml;base64,"
		if !strings.HasPrefix(href, prefix) {
			firstErr = fmt.Errorf("documentation icon is not embedded SVG")
			return tag
		}
		data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, prefix))
		if err != nil {
			firstErr = err
			return tag
		}
		icon := string(data)
		// IDs shared by two isolated images become shared after inlining. Namespace
		// definitions and their fragment references before joining the document.
		index++
		for _, match := range iconID.FindAllStringSubmatch(icon, -1) {
			old := match[1]
			renamed := fmt.Sprintf("doc-icon-%d-%s", index, old)
			icon = strings.ReplaceAll(icon, `id="`+old+`"`, `id="`+renamed+`"`)
			icon = strings.ReplaceAll(icon, `url(#`+old+`)`, `url(#`+renamed+`)`)
			icon = strings.ReplaceAll(icon, `href="#`+old+`"`, `href="#`+renamed+`"`)
		}
		root, err := svgdoc.FindRootSVG(icon)
		if err != nil {
			firstErr = err
			return tag
		}
		header := root.Tag()
		for _, key := range []string{"fill", "stroke", "color"} {
			if svgdoc.ExtractAttr(header, key) == "" {
				value := "black"
				if key == "stroke" {
					value = "none"
				}
				header = setIconAttr(header, key, value)
			}
		}
		var wrapper strings.Builder
		wrapper.WriteString(`<g data-inline-icon="true"`)
		for _, a := range image.Attr {
			switch a.Name.Local {
			case "href":
			case "x", "y", "width", "height", "preserveAspectRatio":
				header = setIconAttr(header, a.Name.Local, svgdoc.EscapeXML(a.Value))
			default:
				fmt.Fprintf(&wrapper, ` %s="%s"`, a.Name.Local, svgdoc.EscapeXML(a.Value))
			}
		}
		wrapper.WriteString(">")
		wrapper.WriteString(header + root.Body())
		wrapper.WriteString("</g>")
		return wrapper.String()
	})
	return result, firstErr
}

func setIconAttr(tag, name, value string) string {
	if svgdoc.ExtractAttr(tag, name) != "" {
		return svgdoc.ReplaceAttr(tag, name, value)
	}
	return strings.Replace(tag, "<svg", `<svg `+name+`="`+value+`"`, 1)
}
