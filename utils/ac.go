package utils

import "container/list"

type TrieNode struct {
	children map[rune]*TrieNode
	fail     *TrieNode
	isEnd    bool
	wordLen  int
}

// ACAutomaton Ac自动机匹配敏感词
type ACAutomaton struct {
	root *TrieNode
}

func NewACAutomaton() *ACAutomaton {
	return &ACAutomaton{
		root: &TrieNode{
			children: make(map[rune]*TrieNode),
		},
	}
}

// AddWord 将敏感词插入前缀树
func (ac *ACAutomaton) AddWord(word string) {
	curr := ac.root
	runes := []rune(word)
	for _, ch := range runes {
		if curr.children[ch] == nil {
			curr.children[ch] = &TrieNode{
				children: make(map[rune]*TrieNode),
			}
		}
		curr = curr.children[ch]
	}
	curr.isEnd = true
	curr.wordLen = len(runes)
}

// Build 构建失败指针
func (ac *ACAutomaton) Build() {
	queue := list.New()

	for _, child := range ac.root.children {
		child.fail = ac.root
		queue.PushBack(child)
	}

	for queue.Len() > 0 {
		curr := queue.Remove(queue.Front()).(*TrieNode)

		for ch, child := range curr.children {
			failNode := curr.fail
			for failNode != nil && failNode.children[ch] == nil {
				failNode = failNode.fail
			}

			if failNode == nil {
				child.fail = ac.root
			} else {
				child.fail = failNode.children[ch]
			}
			queue.PushBack(child)
		}
	}
}

// Replace 高性能过滤：扫描文本，将敏感词替换为指定字符
func (ac *ACAutomaton) Replace(text string, mask rune) string {
	runes := []rune(text)
	curr := ac.root

	for i := 0; i < len(runes); i++ {
		ch := runes[i]

		for curr != nil && curr.children[ch] == nil {
			curr = curr.fail
		}

		if curr == nil {
			curr = ac.root
		} else {
			curr = curr.children[ch]
			temp := curr
			for temp != ac.root {
				if temp.isEnd {
					for j := 0; j < temp.wordLen; j++ {
						runes[i-j] = mask
					}
				}
				temp = temp.fail
			}
		}
	}
	return string(runes)
}
