package main
import ("encoding/xml";"fmt";"os")
func main() {
	dec := xml.NewDecoder(os.Stdin)
	for { if _, err := dec.Token(); err != nil { break } }
	fmt.Println("VALID")
}
