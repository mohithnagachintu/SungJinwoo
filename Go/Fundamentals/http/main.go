package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

type logWriter struct{}

func (lw logWriter) Write(bs []byte) (int, error) {
	fmt.Println("Bytes written: ", len(bs))
	fmt.Println(string(bs))
	return len(bs), nil
}

func main() {
	resp, err := http.Get("http://google.com")
	if err != nil {
		// panic(err)
		fmt.Println("Error: ", err)
		os.Exit(1)
	}
	// fmt.Printf("resp: %+v\n", resp)
	// bs := make([]byte, 99999)
	// _, err = resp.Body.Read(bs)
	// if err != nil {
	// 	fmt.Println("Error reading response body: ", err)
	// 	os.Exit(1)
	// }
	// fmt.Println(string(bs))
	// resp.Body.Close()

	lw := logWriter{}
	io.Copy(lw, resp.Body)

	// io.Copy(os.Stdout, resp.Body)
}
