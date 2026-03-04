package middleware

import (
	"log"
	"net/http"
	"time"
)

// type LogEntry struct {
//     Timestamp  string  `json:"timestamp"`
//     StatusCode int     `json:"status"`
//     Method     string  `json:"method"`
//     Path       string  `json:"path"`
//     DurationMs float64 `json:"duration_ms"`
// }

// func Logging(next http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         start := time.Now()
//         wrapper := &WrapperWriter{
//             ResponseWriter: w,
//             StatusCode:     http.StatusOK,
//         }
//         next.ServeHTTP(wrapper, r)

//         entry := LogEntry{
//             Timestamp:  time.Now().Format(time.RFC3339),
//             StatusCode: wrapper.StatusCode,
//             Method:     r.Method,
//             Path:       r.URL.Path,
//             DurationMs: time.Since(start).Seconds() * 1000,
//         }
//         json.NewEncoder(os.Stdout).Encode(entry)
//     })
// }

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapper := &WrapperWriter{
			ResponseWriter: w,
			StatusCode:     http.StatusOK,
		}
		next.ServeHTTP(wrapper, r)
		log.Printf("%d %s %s %.3fms\n\n", wrapper.StatusCode, r.Method, r.URL.Path, time.Since(start).Seconds()*1000)
	})
}
