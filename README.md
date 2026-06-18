# ShujaaPay Go SDK

Official Go SDK for the ShujaaPay B2B payments API.

## Installation
```bash
go get github.com/ShujaaPay/shujaapay-sdk-go
```

## Usage

```go
package main

import (
	"fmt"
	"github.com/ShujaaPay/shujaapay-sdk-go"
)

func main() {
	client := shujaapay.NewClient("sk_live_...")
	session, _ := client.CreateCheckoutSession(45.00, "USD", "alice@example.com", "https://yourshop.com/callback")
	fmt.Println("Checkout URL:", session["checkoutUrl"])
}
```
