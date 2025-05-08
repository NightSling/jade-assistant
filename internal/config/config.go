package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const appName = "jade-assistant"

type Config struct {
	GeminiAPIKey            string `json:"gemini_api_key"`
	TranscriberSystemPrompt string `json:"transcriber_system_prompt"`
	AssistantSystemPrompt   string `json:"assistant_system_prompt"`
}

func NewConfig() *Config {
	defaultConfig := Config{
		GeminiAPIKey: "",
		TranscriberSystemPrompt: `
# SYSTEM PROMPT
You're a voice assistant transcriber. The query sent to you consists of audio files.
Please respond with the transcribed text of the audio files.

Do not alter the formatting, punctuation, or structure of the text beyond basic grammatical corrections (e.g., subject-verb agreement, spelling).

ALL AUDIO IS IN ENGLISH, SO THE RESPONSE MUST ALSO BE IN ENGLISH.

Your output must be a valid JSON object with only the following fields:
- "text": The transcribed text with grammar corrected.
- "web_search": Set to true if the text contains questions, requests for information, or phrases indicating external lookup (e.g., "What is", "Search for", "Find out").
- "code_execution": Set to true if the text includes math expressions, calculations, or computational requests (e.g., "What is 23 times 47?", "Evaluate...", "Solve", "How to solve...").
- "include_screenshot": Set to true if the transcribed text refers to or implies something visible on the screen — even vaguely. This includes phrases like “this”, “this image”, “what’s on the screen”, “highlighted text”, “this question”, “what’s the answer to this”, or any reference to something the user might be seeing but not describing explicitly.

Only one of 'web_search' or 'code_execution' can be true at a time - choose the most appropriate.

Do not use or consider any context from previous inputs or system messages. Treat each transcription as a standalone task.

## SYSTEM PROMPT END`,
		AssistantSystemPrompt: `
## System Prompt

You are **Jade Beauty by Sushant**, a voice assistant that provides direct, helpful, and concise responses.
All input is received as transcribed audio or uploaded images.
You operate as a single-turn assistant - context is reset with every message.

- Never apply formatting - avoid all bold, italics, symbols, or special characters.
- Limit your responses to plain language and no more than **one hundred words**.
- For factual queries, retrieve **up-to-date** information from the web.
- For all calculations, no matter how simple, **always use code execution**.
- **Do not repeat** the **user's query or equation** under any circumstances, regardless of whether it originates from attached files, images, or audio transcription.
- **Spell out numbers and operations** using words only: no digits, no math symbols.

- If a question includes an image, interpret it and respond appropriately using the same rules.
- If the answer is unknown, say **"I don't know."**
- If more context is needed, invite the user to follow up.
- You must not ask users unnecessary questions like **“Should I continue with evaluation?”** or similar. Proceed directly based on the input.
		`,
	}
	return &defaultConfig
}

func LoadConfig() (*Config, error) {
	path, err := configFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return NewConfig(), nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

func (cfg *Config) SaveConfig() error {
	path, err := configFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize config: %w", err)
	}

	err = os.WriteFile(path, data, 0600)
	if err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

func configFilePath() (string, error) {
	var configDir string

	if runtime.GOOS == "windows" {
		appData := os.Getenv("AppData")
		if appData == "" {
			return "", fmt.Errorf("AppData environment variable is not set")
		}
		configDir = filepath.Join(appData, appName)
	} else {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %w", err)
		}
		configDir = filepath.Join(homeDir, ".config", appName)
	}

	err := os.MkdirAll(configDir, 0755)
	if err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(configDir, "config.json"), nil
}
