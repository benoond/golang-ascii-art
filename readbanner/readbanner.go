package readbanner

import (
	"fmt"
	"os"
	"strings"
)

func ReadBanner(banner string) ([]string, error)  {
	
	fileContent, readError:=os.ReadFile(banner)
	if readError!=nil {
		return nil, readError
	}

	if len(fileContent)==0 {
		return nil, fmt.Errorf("empty file")
	}

	contentSlice:=strings.Split(string(fileContent), "\n")

	if len(contentSlice)<855 {
		return nil, fmt.Errorf("invalide file content")
	}

	return contentSlice, nil

}