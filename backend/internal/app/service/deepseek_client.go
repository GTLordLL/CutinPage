package service

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// ChatMessage 对话消息
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// deepseekRequest 请求结构 (OpenAI 兼容)
type deepseekRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

// deepseekChunk SSE 增量块
type deepseekChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}

// StreamChat 流式调用 DeepSeek API，通过 channel 返回增量文本
// 调用方负责 close(ch)
func (s *Service) StreamChat(messages []ChatMessage, ch chan<- string) {
	defer close(ch)

	reqBody := deepseekRequest{
		Model:    "deepseek-v4-flash",
		Messages: messages,
		Stream:   true,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		ch <- fmt.Sprintf("[错误] 请求序列化失败: %v", err)
		return
	}

	httpReq, err := http.NewRequest("POST", s.DeepSeekURL, strings.NewReader(string(body)))
	if err != nil {
		ch <- fmt.Sprintf("[错误] 创建请求失败: %v", err)
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.DeepSeekKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		ch <- fmt.Sprintf("[错误] API 请求失败: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		log.Printf("[DeepSeek] 错误响应 %d: %s", resp.StatusCode, string(bodyBytes))
		ch <- fmt.Sprintf("[错误] API 返回 %d", resp.StatusCode)
		return
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			return
		}

		var chunk deepseekChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}

		if len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			if content != "" {
				ch <- content
			}
		}
	}

	if err := scanner.Err(); err != nil {
		ch <- fmt.Sprintf("[错误] 流读取失败: %v", err)
	}
}
