package game

type noopMatchStore struct{}

func NewNoopMatchStore() MatchStore { return noopMatchStore{} }

func (noopMatchStore) CreateMatch(string, []MatchPlayerInfo) (int64, error) { return 0, nil }
func (noopMatchStore) AppendLog(int64, int, string) error                   { return nil }
func (noopMatchStore) FinishMatch(int64, string, string) error              { return nil }
