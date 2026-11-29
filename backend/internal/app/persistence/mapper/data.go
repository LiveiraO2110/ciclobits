package mapper

import "time"

// layoutData é o formato de data do contrato da API (AAAA-MM-DD).
const layoutData = "2006-01-02"

func formatarData(t time.Time) string {
	return t.Format(layoutData)
}

func formatarDataOpcional(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(layoutData)
	return &s
}
