package storageengine

import (
	"bytes"
	"log"
	"os"
)

type LogStorageEngine struct {
	Filepath  string
	Separator byte
}

func (l *LogStorageEngine) Get(k string) (string, error) {
	var line bytes.Buffer
	const BUFFER_SIZE = 256
	buffer := make([]byte, BUFFER_SIZE)

	f, err := os.OpenFile(l.Filepath, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		return "", err
	}
	defer f.Close()

	n := 0
	for at := 0; ; at += n {
		n, err := f.ReadAt(buffer, int64(at))
		readErr := err.Error()
		if err != nil && readErr != "EOF" {
			return "", err
		}

		if n == 0 {
			break
		}

		s := bytes.SplitSeq(buffer, []byte("\n"))
		for logline := range s {
			if _, err := line.Write(logline); err != nil {
				return "", err
			}

			if line.Len() == 0 {
				break
			}

			sepIdx := bytes.IndexByte(line.Bytes(), l.Separator)
			if sepIdx == -1 {
				line.Reset()
				continue
			}

			if line.String()[:sepIdx] == k {
				return line.String()[sepIdx+1:], nil
			}

			line.Reset()
		}

		if readErr == "EOF" {
			break
		}
	}

	return "", err
}

func (l *LogStorageEngine) Set(k, v string) {
	f, err := os.OpenFile(l.Filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	line := k + string(l.Separator) + v + "\n"
	if _, err := f.Write([]byte(line)); err != nil {
		log.Fatal(err)
	}
}
