package main

import "fmt"

func GraficoSVG(r Result) string {
	bars := ""
	for i, c := range r.Cards {
		y := 70 + i*56
		w := c.Score * 5.2
		bars += fmt.Sprintf("<text x=\"24\" y=\"%d\" fill=\"#f5ede4\" font-size=\"17\">%s</text>"+
			"<rect x=\"24\" y=\"%d\" width=\"%.1f\" height=\"22\" rx=\"11\" fill=\"#fb923c\"/>"+
			"<text x=\"%.1f\" y=\"%d\" fill=\"#ffffff\" font-size=\"16\" font-weight=\"bold\">%v</text>",
			y, c.Name, y+8, w, 36+w, y+25, c.Score)
	}
	h := 90 + len(r.Cards)*56
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 640 %d\" width=\"640\" height=\"%d\">"+
		"<rect width=\"640\" height=\"%d\" rx=\"24\" fill=\"#0a0f14\"/>"+
		"<text x=\"24\" y=\"42\" fill=\"#ffffff\" font-size=\"24\" font-weight=\"bold\">ARA 1820 · sleep score</text>%s</svg>\n",
		h, h, h, bars)
}
