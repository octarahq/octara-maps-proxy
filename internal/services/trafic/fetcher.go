package trafic

import (
	"encoding/xml"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
)

func GetBFLastTimestamp() int {
	url := "http://tipi.bison-fute.gouv.fr/bison-fute-ouvert/publicationsDIR/Evenementiel-DIR/grt/RRN/index.txt"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	b, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return 0
	}

	lines := strings.Split(string(b), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		s := strings.TrimSpace(lines[i])
		if s == "" {
			continue
		}
		if v, err := strconv.Atoi(s); err == nil {
			return v
		}
	}
	return 0
}

func BFFetcher(timestamp int) (SoapEnvelope, error) {
	url := fmt.Sprintf("http://tipi.bison-fute.gouv.fr/bison-fute-ouvert/publicationsDIR/Evenementiel-DIR/grt/RRN/%d.xml", timestamp)
	fmt.Println(url)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return SoapEnvelope{}, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return SoapEnvelope{}, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return SoapEnvelope{}, err
	}

	if resp.StatusCode != http.StatusOK {
		body := strings.TrimSpace(string(b))
		if len(body) > 200 {
			body = body[:200]
		}
		return SoapEnvelope{}, fmt.Errorf("bison-fute request failed: status=%d body=%q", resp.StatusCode, body)
	}

	trimmed := strings.TrimSpace(string(b))
	if strings.HasPrefix(strings.ToLower(trimmed), "<html") {
		body := trimmed
		if len(body) > 200 {
			body = body[:200]
		}
		return SoapEnvelope{}, fmt.Errorf("unexpected HTML response from bison-fute: %q", body)
	}

	var envelope SoapEnvelope
	err = xml.Unmarshal(b, &envelope)
	if err != nil {
		return SoapEnvelope{}, err
	}

	return envelope, nil
}
