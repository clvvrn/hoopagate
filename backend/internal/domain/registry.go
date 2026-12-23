package domain

import "sort"

type Registry struct {
	domains map[string]*Domain
}

func (r *Registry) Get(graph string) (*Domain, bool) {
	d, ok := r.domains[graph]

	return d, ok
}

func (r *Registry) All() []*Domain {
	all := make([]*Domain, 0, len(r.domains))
	for _, d := range r.domains {
		all = append(all, d)
	}

	sort.Slice(all, func(i, j int) bool { return all[i].Graph < all[j].Graph })

	return all
}
