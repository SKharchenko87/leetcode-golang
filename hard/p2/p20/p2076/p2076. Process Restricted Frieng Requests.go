package p2076

type dsu []int

func NewDsu(n int) dsu {
	res := make(dsu, n)
	for i := range n {
		res[i] = i
	}
	return res
}

func (d *dsu) Find(x int) int {
	root := (*d)[x]
	if root == x {
		return root
	}
	(*d)[x] = d.Find(root)
	return (*d)[x]
}

func (d *dsu) Union(x, y int) {
	rootX, rootY := d.Find(x), d.Find(y)
	if rootX < rootY {
		(*d)[rootY] = rootX
	} else if rootX > rootY {
		(*d)[rootX] = rootY
	}
}

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	l := len(requests)
	res := make([]bool, l)
	dsu := NewDsu(n)
LOOP:
	for i, req := range requests {
		root0, root1 := dsu.Find(req[0]), dsu.Find(req[1])
		root0, root1 = min(root0, root1), max(root0, root1)
		for _, restriction := range restrictions {
			rootRestriction0 := dsu.Find(restriction[0])
			rootRestriction1 := dsu.Find(restriction[1])
			rootRestriction0, rootRestriction1 = min(rootRestriction0, rootRestriction1), max(rootRestriction0, rootRestriction1)
			if rootRestriction0 == root0 && rootRestriction1 == root1 {
				continue LOOP
			}

		}
		res[i] = true
		dsu.Union(root0, root1)
	}
	return res
}
