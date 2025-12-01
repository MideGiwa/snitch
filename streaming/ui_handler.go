package streaming

import (
	"fmt"
	"net/http"
)

// ServeUI serves a simple HTML page for viewing logs.
func ServeUI(endpoint string) http.HandlerFunc {
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>Snitch Live Logs</title>
    <style>
        body { font-family: monospace; background: #222; color: #eee; padding: 20px; }
        #logs { white-space: pre-wrap; }
        .log-entry { margin-bottom: 5px; border-bottom: 1px solid #444; padding: 5px; }
        .level-info { color: #4caf50; }
        .level-warn { color: #ff9800; }
        .level-error { color: #f44336; }
        .level-debug { color: #2196f3; }
        .meta { color: #888; font-size: 0.9em; }
    </style>
</head>
<body>
    <h1>Live Logs</h1>
    <div id="logs"></div>
    <script>
        const evtSource = new EventSource("%s");
        const logsDiv = document.getElementById("logs");

        evtSource.onmessage = function(event) {
            const entry = JSON.parse(event.data);
            const div = document.createElement("div");
            div.className = "log-entry";
            
            const ts = new Date(entry.timestamp).toLocaleTimeString();
            const levelClass = "level-" + entry.level;
            
            div.innerHTML = "<span style='color:#888'>[" + ts + "]</span> " +
                            "<strong class='" + levelClass + "'>" + entry.level.toUpperCase() + "</strong>: " +
                            entry.message + 
                            " <span class='meta'>(" + entry.file + ":" + entry.line + ")</span>";
            
            logsDiv.prepend(div);
            if (logsDiv.children.length > 1000) {
                logsDiv.removeChild(logsDiv.lastChild);
            }
        };
    </script>
</body>
</html>
`, endpoint)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	}
}
