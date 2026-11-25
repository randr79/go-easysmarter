package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type keyInfo struct {
	RC4 string
	RSA struct {
		Modulus         uint64
		PublicExponent  uint64
		PrivateExponent uint64
	}
}

func main() {

	url := flag.String("url", "", "the url to download the firmware from")
	file := flag.String("file", "", "the firmware file to use")
	flag.Parse()
	if (*url == "") == (*file == "") {
		fmt.Print("Either url or file needs to be given, not both")
		flag.Usage()
		os.Exit(1)
	}
	var content []byte
	var err error
	if *url != "" {
		content, err = download(*url)
	} else {
		content, err = os.ReadFile(*file)
	}
	if err != nil {
		fmt.Printf("could not open file/url (%s%s)\n%s", *file, *url, err.Error())
		os.Exit(2)
	}
	var keys *keyInfo
	keys, err = extractKeys(content)
	if err != nil {
		fmt.Printf("could not extract keys from file/url (%s%s)\n%s", *file, *url, err.Error())
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "    ")
	err = enc.Encode(keys)
	if err != nil {
		fmt.Printf("could not output keys (%#v) as json\n%s", *keys, err.Error())
		os.Exit(2)
	}
	os.Exit(0)
}

func download(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if strings.HasSuffix(strings.ToLower(url), ".zip") {
		return extractZip(data)
	}

	return data, nil
}

func extractZip(data []byte) ([]byte, error) {
	reader := bytes.NewReader(data)
	zipReader, err := zip.NewReader(reader, int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("failed to read zip file: %w", err)
	}

	var result []byte

	for _, file := range zipReader.File {
		if strings.HasSuffix(strings.ToLower(file.Name), ".bin") {
			f, err := file.Open()
			if err != nil {
				return nil, fmt.Errorf("failed to open file in zip: %w", err)
			}
			defer f.Close()

			content, err := io.ReadAll(f)
			if err != nil {
				return nil, fmt.Errorf("failed to read file from zip: %w", err)
			}

			result = append(result, content...)
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no .bin files found in zip archive")
	}

	return result, nil
}

func extractKeys(content []byte) (*keyInfo, error) {

	rc4Key := extractRC4Key(content)
	if rc4Key == nil {
		return nil, fmt.Errorf("could not find RC4 key in content")
	}

	rsaMod, rsaExp, rsaPriv := findRSA64Keys(content)
	if rsaMod == 0 {
		return nil, fmt.Errorf("could not find valid RSA64 keys in content")
	}

	result := &keyInfo{}
	result.RC4 = string(rc4Key)
	result.RSA.Modulus = rsaMod
	result.RSA.PublicExponent = rsaExp
	result.RSA.PrivateExponent = rsaPriv

	return result, nil
}

func findRSA64Keys(content []byte) (uint64, uint64, uint64) {
	expPattern := []byte{0x01, 0x00, 0x01}

	for i := 0; i < len(content)-10; i++ {
		if bytes.Equal(content[i:i+3], expPattern) {
			modIndex := i - 11
			privIndex := i + 6

			if modIndex >= 0 && privIndex+8 <= len(content) {
				mod := binary.LittleEndian.Uint64(content[modIndex : modIndex+8])
				priv := binary.LittleEndian.Uint64(content[privIndex : privIndex+8])

				if mod != 0 && priv != 0 && !isBadPattern(mod) && !isBadPattern(priv) {
					return mod, 65537, priv
				}
			}
		}
	}

	return 0, 0, 0
}

func isBadPattern(val uint64) bool {
	if val == 0 || val == ^uint64(0) {
		return true
	}

	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, val)

	allSame := true
	for i := 1; i < 8; i++ {
		if b[i] != b[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return true
	}

	allAlt := true
	for i := 0; i < 8; i++ {
		expected := byte(0xff)
		if i%2 == 1 {
			expected = 0x00
		}
		if b[i] != expected {
			allAlt = false
			break
		}
	}
	if allAlt {
		return true
	}

	if val < 1000000 {
		return true
	}

	return false
}

func extractRC4Key(content []byte) []byte {

	if index := bytes.Index(content, []byte("Ei2HNryt")); index == -1 {
		return nil
	} else if index+256 > len(content) {
		return nil
	} else {
		return content[index : index+256]
	}

}
