package designpage

import (
	"bytes"
	"encoding/base64"
	"html/template"
)

type pageData struct {
	Audio template.URL
	PR    string
	Name  string // the pull request's title and number: the link's words and the page's title
	Items []Paragraph
}

var pageTmpl = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Name}}</title>
<style>
html{color-scheme:light dark}
body{font:1.1rem/1.5 system-ui,sans-serif;max-width:40rem;margin:0 auto;padding:1rem;overflow-wrap:anywhere}
#play{display:block;width:100%;min-height:4.5rem;font-size:1.6rem;border:0;border-radius:1rem;background:#2457c5;color:#fff}
#bar{display:block;width:100%;margin:1.2rem 0;height:2rem}
.who{font-weight:bold;margin-right:.4em}
h2{font-size:1.2rem;margin:1.6rem 0 .4rem}
p{margin:.4rem 0}
</style>
</head>
<body>
<button id="play" type="button">Play</button>
<input id="bar" type="range" min="0" max="1000" value="0" aria-label="Position">
<p><a href="{{.PR}}">{{.Name}}</a></p>
<audio id="audio" preload="auto" data-src="{{.Audio}}"></audio>
<noscript><p>Open this page in a browser to play it: scripts don't run here.</p></noscript>
<p id="problem" role="alert" hidden></p>
<main>
{{range .Items}}{{if .Heading}}<h2><span class="who">{{.Actor}}</span> {{index .Sentences 0}}</h2>
{{else}}<p><span class="who">{{.Actor}}</span> {{range $i, $s := .Sentences}}{{if $i}} {{end}}{{$s}}{{end}}</p>
{{end}}{{end}}</main>
<script>
var a=document.getElementById("audio"),b=document.getElementById("play"),r=document.getElementById("bar");
function problem(e){var p=document.getElementById("problem");p.hidden=false;p.textContent="The recording can't be played: "+(e&&e.message||"the browser gives no reason");}
// The browser gets the recording as a Blob: that way it was played and moved on an iPhone.
a.src=URL.createObjectURL(new Blob([Uint8Array.from(atob(a.dataset.src.split(",")[1]),function(c){return c.charCodeAt(0);})],{type:"audio/mpeg"}));
b.addEventListener("click",function(){if(a.paused){a.play().catch(problem);}else{a.pause();}});
a.addEventListener("error",function(){problem(a.error);});
a.addEventListener("play",function(){b.textContent="Pause";});
a.addEventListener("pause",function(){b.textContent="Play";});
a.addEventListener("ended",function(){b.textContent="Play";});
a.addEventListener("timeupdate",function(){if(a.duration){r.value=Math.round(a.currentTime/a.duration*1000);}});
r.addEventListener("input",function(){if(a.duration){a.currentTime=r.value/1000*a.duration;}});
</script>
</body>
</html>
`))

// renderPage makes the page: the MP3 inside it, the heard text in order, and a link to the pull request.
func renderPage(mp3 []byte, pr, name string, items []Paragraph) ([]byte, error) {
	var buf bytes.Buffer
	err := pageTmpl.Execute(&buf, pageData{
		Audio: template.URL("data:audio/mpeg;base64," + base64.StdEncoding.EncodeToString(mp3)),
		PR:    pr,
		Name:  name,
		Items: items,
	})
	return buf.Bytes(), err
}
