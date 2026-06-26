// Uso: go run golang/v1_consumo_directo.go 10
package main

import (
    "fmt"
    "io/ioutil"
    "net/http"
    "os"
    "strconv"
    "strings"
)

func main() {
    num := 10
    if len(os.Args) > 1 {
        n, _ := strconv.Atoi(os.Args[1])
        num = n
    }
    soapBody := `<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
  <soap:Body>
    <NumberToWords xmlns="http://www.dataaccess.com/webservicesserver/">
      <ubiNum>` + strconv.Itoa(num) + `</ubiNum>
    </NumberToWords>
  </soap:Body>
</soap:Envelope>`
    resp, _ := http.Post(
        "https://www.dataaccess.com/webservicesserver/NumberConversion.wso",
        "text/xml; charset=utf-8",
        strings.NewReader(soapBody),
    )
    defer resp.Body.Close()
    body, _ := ioutil.ReadAll(resp.Body)
    fmt.Println(string(body))
}
