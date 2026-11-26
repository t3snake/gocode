package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	var prompt string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}

	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))

	retcode := runAgentLoop(client, prompt)
	os.Exit(retcode)
}

// get tools registered to be advertised to the LLM
func getToolList() []openai.ChatCompletionToolUnionParam {
	return []openai.ChatCompletionToolUnionParam{
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: openai.FunctionDefinitionParam{
					Name:        ReadToolName,
					Description: openai.String("Read and return contents of a file"),
					Parameters: openai.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"file_path": map[string]any{
								"type":        "string",
								"description": "path of the file to read",
							},
						},
						"required": []string{"file_path"},
					},
					Strict: openai.Bool(true),
				},
			},
		},
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: openai.FunctionDefinitionParam{
					Name:        WriteToolName,
					Description: openai.String("Write content to a file"),
					Parameters: openai.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"file_path": map[string]any{
								"type":        "string",
								"description": "path of the file to read",
							},
							"content": map[string]any{
								"type":        "string",
								"description": "The content to write to the file",
							},
						},
						"required": []string{"file_path", "content"},
					},
					Strict: openai.Bool(true),
				},
			},
		},
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: openai.FunctionDefinitionParam{
					Name:        BashToolName,
					Description: openai.String("Execute a shell command"),
					Parameters: openai.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"command": map[string]any{
								"type":        "string",
								"description": "The command to execute",
							},
						},
						"required": []string{"command"},
					},
					Strict: openai.Bool(true),
				},
			},
		},
	}
}

// Creates a ChatCompletion message with role "user" and prompt as content
func createUserMessage(prompt string) openai.ChatCompletionMessageParamUnion {
	return openai.ChatCompletionMessageParamUnion{
		OfUser: &openai.ChatCompletionUserMessageParam{
			Content: openai.ChatCompletionUserMessageParamContentUnion{
				OfString: openai.String(prompt),
			},
		},
	}
}

// Creates a ChatCompletion message with role "assistant" and prompt_response as content
func createAssistantMessage(response openai.ChatCompletionChoice) openai.ChatCompletionMessageParamUnion {
	asst_msg := response.Message.ToAssistantMessageParam()
	return openai.ChatCompletionMessageParamUnion{
		OfAssistant: &asst_msg,
	}
}

// Creates a ChatCompletion message with role "tool" and tool_result as content
func createToolMessage(tool_id, tool_result string) openai.ChatCompletionMessageParamUnion {
	return openai.ChatCompletionMessageParamUnion{
		OfTool: &openai.ChatCompletionToolMessageParam{
			ToolCallID: tool_id,
			Content: openai.ChatCompletionToolMessageParamContentUnion{
				OfString: openai.String(tool_result),
			},
		},
	}
}

func createSystemMessage(message string) openai.ChatCompletionMessageParamUnion {
	return openai.ChatCompletionMessageParamUnion{
		OfSystem: &openai.ChatCompletionSystemMessageParam{
			Content: openai.ChatCompletionSystemMessageParamContentUnion{
				OfString: openai.String(message),
			},
		},
	}
}

type SkillFrontMatter struct {
	Name        string
	Description string
}

func generateSkillMessage() (string, bool) {
	// TODO check .claude/skills folder if it exists
	// use yaml parser on valid skill files and broadcast available skills to the ai
	workingdir, err := os.Getwd()
	if err != nil {
		return "", false
	}

	skills_path := fmt.Sprintf("%s/.claude/skills", workingdir)

	direntries, err := os.ReadDir(skills_path)
	if err != nil {
		return "", false
	}

	skill_registry := make([]SkillFrontMatter, 0)

	for _, direntry := range direntries {
		if !direntry.IsDir() {
			continue
		}

		subskill_path := fmt.Sprintf("%s/%s", skills_path, direntry.Name())
		subdirentries, err := os.ReadDir(subskill_path)
		if err != nil {
			continue
		}

		for _, subdirentry := range subdirentries {
			if subdirentry.IsDir() || subdirentry.Name() != "SKILLS.md" {
				continue
			}

			skill_md_path := fmt.Sprintf("%s/%s", subskill_path, subdirentry.Name())
			yamldata, err := ParseYamlFrontmatter(skill_md_path)
			if err != nil {
				continue
			}

			name, ok := yamldata["name"]
			if !ok {
				continue
			}

			description, ok := yamldata["description"]
			if !ok {
				continue
			}

			skill_registry = append(skill_registry, SkillFrontMatter{
				Name:        name,
				Description: description,
			})
		}
	}

	if len(skill_registry) == 0 {
		return "", false
	}

	content := "You have access to following skills:\n\n"

	for _, skillentry := range skill_registry {
		content = fmt.Sprintf("%s- %s: %s\n", content, skillentry.Name, skillentry.Description)
	}

	return content, true
}

func runAgentLoop(client openai.Client, prompt string) (exitcode int) {
	// messages array that maintains chat history
	messages := make([]openai.ChatCompletionMessageParamUnion, 100)

	skill_msg, are_skills_available := generateSkillMessage()

	msg_len := 1
	messages[0] = createUserMessage(prompt)

	if are_skills_available {
		msg_len = 2
		messages[1] = createSystemMessage(skill_msg)
	}

	// initial message with given prompt

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs will appear here!")

	for {
		resp, err := client.Chat.Completions.New(context.Background(),
			openai.ChatCompletionNewParams{
				Model:    "anthropic/claude-haiku-4.5",
				Messages: messages[:msg_len],
				Tools:    getToolList(),
			},
		)

		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			error_msg := fmt.Sprintf("error: %v\n", err)

			messages[msg_len] = createUserMessage(error_msg)
			msg_len++
			continue
		}

		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}

		choice := resp.Choices[0] //.Message.Content
		response_message := fmt.Sprint(choice.Message.Content)

		// always add response to message array with assistant role
		messages[msg_len] = createAssistantMessage(choice)
		msg_len++

		results := make([]string, len(choice.Message.ToolCalls))
		if choice.FinishReason == "tool_calls" && len(choice.Message.ToolCalls) != 0 {
			tool_calls := choice.Message.ToolCalls
			for idx, tool_call := range tool_calls {
				results[idx], err = ExecuteToolCall(tool_call)
				if err != nil {
					fmt.Fprintf(os.Stderr, "%s\n", err.Error())
					continue
				}

				fmt.Fprintf(os.Stderr, "===== debug info: tool info =====\nname: %s\nparams: %s\nresult: %s\n===== END =====\n",
					tool_call.Function.Name, tool_call.Function.Arguments, results[idx])

				messages[msg_len] = createToolMessage(tool_call.ID, results[idx])
				msg_len++
			}
		} else {
			fmt.Println(response_message)
			break
		}
	}

	return 0
}
