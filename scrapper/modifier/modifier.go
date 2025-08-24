package modifier

import (
	"bytes"
	"math/rand"
	"strings"

	"golang.org/x/net/html"

)

func addAttribute(n *html.Node, key, value string) {
	for i, attribute := range n.Attr {
		if attribute.Key == key {
			n.Attr[i].Val = value
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{
		Key: key,
		Val: value,
	})
}

func AddKeywordAttribute(htmlString, keyword string) (string, error){
	doc, err := html.Parse(strings.NewReader(htmlString))
	if err != nil {
		return "", err
	}

	// рекурсивный обход дочерних нод
	var helper func(node *html.Node)
	helper = func(node *html.Node){
		if node.Type == html.ElementNode {
			if node.Data == "title" || node.Data == "h1" {
				addAttribute(node, "keyword", keyword) // test
			}

			if (node.Data == "p" || node.Data == "span" || node.Data == "li") && rand.Intn(2) == 0 {
			addAttribute(node, "keyword", keyword)
		}
		}

		

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			helper(child)
		}
	}

	helper(doc)

	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err != nil {
		return  "", err
	}

	return buf.String(), nil
}