// Command probe is a DEV-ONLY harness to compare NetAPI output with mmc.
// It is not shipped as a product CLI.
package main

import (
"fmt"

"smblens/internal/version"
)

func main() { fmt.Println("SMBLens probe", version.Version) }