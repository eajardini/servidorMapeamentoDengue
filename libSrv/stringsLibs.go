package libSrv

import "strings"

func DateReturn(datePar *string) *string {
	if datePar != nil {
		datePar = &strings.Split(*datePar, "T")[0]
	} else {
		vazio := ""
		datePar = &vazio
	}

	return datePar
}
