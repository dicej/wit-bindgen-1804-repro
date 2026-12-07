// Minimal reproduction for
// https://github.com/bytecodealliance/wit-bindgen/issues/1804.
//
// The guest makes many sequential wasi:http/client.send calls (plus
// interleaved wasi:clocks sleeps) within one component instance, using
// go.bytecodealliance.org/wasi's wasihttp.DefaultClient - the officially
// maintained net/http adapter componentize-go's own README points to for
// building wasi:http components.
//
// Each outbound request with a body makes wasihttp.Transport.RoundTrip
// spawn a goroutine to stream that body (and the trailers future)
// concurrently with the same call's own client.Send into the component -
// see go.bytecodealliance.org/wasi@v0.1.3's wasihttp/roundtripper_p3.go,
// toWASIRequest. At volume this reliably produces "cannot enter component
// instance" wasm traps, and eventually the
// `task_state::get().is_null()` assertion panic from async_support.rs.
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"time"

	"go.bytecodealliance.org/wasi/wasihttp"
)

const (
	targetURL     = "http://127.0.0.1:8080/"
	requestCount  = 200
	clockWaitEach = 5 // send a wasi:clocks sleep every N requests
)

func runMain() int {
	client := wasihttp.DefaultClient

	failures := 0
	for i := 0; i < requestCount; i++ {
		body := bytes.NewReader([]byte(fmt.Sprintf(`{"seq":%d}`, i)))
		req, err := http.NewRequest(http.MethodPost, targetURL, body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "request %d: build error: %v\n", i, err)
			failures++
			continue
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			failures++
			fmt.Fprintf(os.Stderr, "request %d: FAILED: %v\n", i, err)
		} else {
			resp.Body.Close()
			fmt.Printf("request %d: ok (status %d)\n", i, resp.StatusCode)
		}

		if i%clockWaitEach == 0 {
			time.Sleep(10 * time.Millisecond)
		}
	}

	fmt.Printf("done: %d/%d requests failed\n", failures, requestCount)
	if failures > 0 {
		return 1
	}
	return 0
}
