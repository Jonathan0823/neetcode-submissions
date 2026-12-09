type Trie struct { 
	children [26]*Trie
	isEnd bool
}

type WordDictionary struct {
	root *Trie
}

func Constructor() WordDictionary {
	return WordDictionary{
		root: &Trie{},
	}
}

func (this *WordDictionary) AddWord(word string)  {
	cur := this.root
    for _, b := range word { 
		idx := b - 'a'
		if cur.children[idx] == nil { 
			cur.children[idx] = &Trie{}
		}
		cur = cur.children[idx]
	}
	cur.isEnd = true
}

func (this *WordDictionary) Search(word string) bool {
	var dfs func(node *Trie, i int) bool
	dfs = func(node *Trie, i int) bool { 
		if node == nil { 
			return false
		}

		if i == len(word) { 
			return node.isEnd
		}

		if word[i] == '.' { 
			for _, child := range node.children { 
				if child != nil && dfs(child, i + 1) { 
					return true
				}
			}
			return false
		}

		return dfs(node.children[word[i] - 'a'], i + 1)
	}

	return dfs(this.root, 0)
}
