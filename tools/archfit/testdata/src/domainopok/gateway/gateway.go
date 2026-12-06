package gateway

import "domainopok/domain"

type QuestionRepository struct{}

func (r *QuestionRepository) Load(q *domain.Question, list domain.List, a domain.AudioID) bool {
	q.SetAudio(a)
	q.Reset()
	_ = q.ID()
	_ = list.Count(1)

	return q.IsExpired(1) && list.Has(1)
}
