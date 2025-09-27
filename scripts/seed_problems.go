package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/AAAxianyu/CodeRoulette-be/internal/config"
	"github.com/AAAxianyu/CodeRoulette-be/internal/database"
)

// ProblemData 题目数据
type ProblemData struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Difficulty  int        `json:"difficulty"`
	TimeLimit   int        `json:"time_limit"`
	MemoryLimit int        `json:"memory_limit"`
	TestCases   []TestCase `json:"test_cases"`
	Solution    string     `json:"solution"`
	Tags        []string   `json:"tags"`
}

// TestCase 测试用例
type TestCase struct {
	Input  string `json:"input"`
	Output string `json:"output"`
}

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("加载配置失败:", err)
	}

	// 初始化数据库
	if err := database.Init(&cfg.Database); err != nil {
		log.Fatal("初始化数据库失败:", err)
	}
	defer database.Close()

	// 执行数据库迁移
	if err := database.Migrate(); err != nil {
		log.Fatal("数据库迁移失败:", err)
	}

	// 初始化题目数据
	problems := []ProblemData{
		{
			Title:       "两数之和",
			Description: "给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出和为目标值的那两个整数，并返回它们的数组下标。",
			Difficulty:  1,
			TimeLimit:   1000,
			MemoryLimit: 64,
			TestCases: []TestCase{
				{Input: "[2,7,11,15]\n9", Output: "[0,1]"},
				{Input: "[3,2,4]\n6", Output: "[1,2]"},
				{Input: "[3,3]\n6", Output: "[0,1]"},
			},
			Solution: "func twoSum(nums []int, target int) []int {\n    m := make(map[int]int)\n    for i, num := range nums {\n        if j, ok := m[target-num]; ok {\n            return []int{j, i}\n        }\n        m[num] = i\n    }\n    return nil\n}",
			Tags:     []string{"数组", "哈希表"},
		},
		{
			Title:       "最长公共前缀",
			Description: "编写一个函数来查找字符串数组中的最长公共前缀。如果不存在公共前缀，返回空字符串。",
			Difficulty:  1,
			TimeLimit:   1000,
			MemoryLimit: 64,
			TestCases: []TestCase{
				{Input: "[\"flower\",\"flow\",\"flight\"]", Output: "\"fl\""},
				{Input: "[\"dog\",\"racecar\",\"car\"]", Output: "\"\""},
			},
			Solution: "func longestCommonPrefix(strs []string) string {\n    if len(strs) == 0 {\n        return \"\"\n    }\n    prefix := strs[0]\n    for i := 1; i < len(strs); i++ {\n        for !strings.HasPrefix(strs[i], prefix) {\n            prefix = prefix[:len(prefix)-1]\n            if prefix == \"\" {\n                return \"\"\n            }\n        }\n    }\n    return prefix\n}",
			Tags:     []string{"字符串"},
		},
		{
			Title:       "有效的括号",
			Description: "给定一个只包括 '('，')'，'{'，'}'，'['，']' 的字符串 s ，判断字符串是否有效。",
			Difficulty:  2,
			TimeLimit:   1000,
			MemoryLimit: 64,
			TestCases: []TestCase{
				{Input: "\"()\"", Output: "true"},
				{Input: "\"()[]{}\"", Output: "true"},
				{Input: "\"(]\"", Output: "false"},
				{Input: "\"([)]\"", Output: "false"},
			},
			Solution: "func isValid(s string) bool {\n    stack := []rune{}\n    pairs := map[rune]rune{\n        ')': '(',\n        '}': '{',\n        ']': '[',\n    }\n    for _, char := range s {\n        if char == '(' || char == '{' || char == '[' {\n            stack = append(stack, char)\n        } else if char == ')' || char == '}' || char == ']' {\n            if len(stack) == 0 || stack[len(stack)-1] != pairs[char] {\n                return false\n            }\n            stack = stack[:len(stack)-1]\n        }\n    }\n    return len(stack) == 0\n}",
			Tags:     []string{"栈", "字符串"},
		},
		{
			Title:       "合并两个有序链表",
			Description: "将两个升序链表合并为一个新的升序链表并返回。新链表是通过拼接给定的两个链表的所有节点组成的。",
			Difficulty:  2,
			TimeLimit:   1000,
			MemoryLimit: 64,
			TestCases: []TestCase{
				{Input: "[1,2,4]\n[1,3,4]", Output: "[1,1,2,3,4,4]"},
				{Input: "[]\n[]", Output: "[]"},
				{Input: "[]\n[0]", Output: "[0]"},
			},
			Solution: "func mergeTwoLists(l1 *ListNode, l2 *ListNode) *ListNode {\n    dummy := &ListNode{}\n    current := dummy\n    for l1 != nil && l2 != nil {\n        if l1.Val <= l2.Val {\n            current.Next = l1\n            l1 = l1.Next\n        } else {\n            current.Next = l2\n            l2 = l2.Next\n        }\n        current = current.Next\n    }\n    if l1 != nil {\n        current.Next = l1\n    } else {\n        current.Next = l2\n    }\n    return dummy.Next\n}",
			Tags:     []string{"链表", "递归"},
		},
		{
			Title:       "爬楼梯",
			Description: "假设你正在爬楼梯。需要 n 阶你才能到达楼顶。每次你可以爬 1 或 2 个台阶。你有多少种不同的方法可以爬到楼顶呢？",
			Difficulty:  2,
			TimeLimit:   1000,
			MemoryLimit: 64,
			TestCases: []TestCase{
				{Input: "2", Output: "2"},
				{Input: "3", Output: "3"},
				{Input: "4", Output: "5"},
			},
			Solution: "func climbStairs(n int) int {\n    if n <= 2 {\n        return n\n    }\n    a, b := 1, 2\n    for i := 3; i <= n; i++ {\n        a, b = b, a+b\n    }\n    return b\n}",
			Tags:     []string{"动态规划", "数学"},
		},
	}

	// 插入题目数据
	for _, problemData := range problems {
		// 序列化测试用例
		testCasesJSON, err := json.Marshal(problemData.TestCases)
		if err != nil {
			log.Printf("序列化测试用例失败: %v", err)
			continue
		}

		// 序列化标签
		tagsJSON, err := json.Marshal(problemData.Tags)
		if err != nil {
			log.Printf("序列化标签失败: %v", err)
			continue
		}

		// 创建题目记录
		problem := &database.Problem{
			Title:       problemData.Title,
			Description: problemData.Description,
			Difficulty:  problemData.Difficulty,
			TimeLimit:   problemData.TimeLimit,
			MemoryLimit: problemData.MemoryLimit,
			TestCases:   string(testCasesJSON),
			Solution:    problemData.Solution,
			Tags:        string(tagsJSON),
			IsActive:    true,
		}

		if err := database.DB.Create(problem).Error; err != nil {
			log.Printf("创建题目失败: %v", err)
			continue
		}

		fmt.Printf("已创建题目: %s (ID: %d)\n", problem.Title, problem.ID)
	}

	fmt.Println("题目数据初始化完成")
}

