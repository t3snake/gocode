package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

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

type SkillData struct {
	Name        string
	Description string
	Prompt      string
}

func parseSkills() (skill_message string, skills_data []SkillData, err error) {
	// TODO check .claude/skills folder if it exists
	// use yaml parser on valid skill files and broadcast available skills to the ai
	skills_registry := make([]SkillData, 0)

	workingdir, err := os.Getwd()
	if err != nil {
		return "", skills_registry, fmt.Errorf("Error getting working dir: %v", err)
	}

	fmt.Fprintf(os.Stderr, "WOrking dir: %s\n", workingdir)

	skills_path := fmt.Sprintf("%s/.claude/skills", workingdir)

	direntries, err := os.ReadDir(skills_path)
	if err != nil {
		return "", skills_registry, fmt.Errorf("Error reading skills path: %v", err)
	}

	for _, direntry := range direntries {
		if !direntry.IsDir() {
			continue
		}

		fmt.Fprintf(os.Stderr, "Possible skill found %s\n", direntry.Name())

		subskill_path := fmt.Sprintf("%s/%s", skills_path, direntry.Name())
		subdirentries, err := os.ReadDir(subskill_path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading skill %s: %v\n", direntry.Name(), err)
			continue
		}

		for _, subdirentry := range subdirentries {
			if subdirentry.IsDir() || subdirentry.Name() != "SKILL.md" {
				continue
			}

			skill_md_path := fmt.Sprintf("%s/%s", subskill_path, subdirentry.Name())
			fmt.Fprintf(os.Stderr, "Possible skill.md found %s\n", skill_md_path)
			yamldata, err := ParseYamlFrontmatter(skill_md_path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading skill.md %s: %v\n", subdirentry.Name(), err)
				continue
			}

			name, ok := yamldata["name"]
			if !ok {
				fmt.Fprintf(os.Stderr, "No name property found in yaml map for %s skipping\n", subdirentry.Name())
				continue
			}

			description, ok := yamldata["description"]
			if !ok {
				fmt.Fprintf(os.Stderr, "No desc property found in yaml map for %s skipping\n", subdirentry.Name())
				continue
			}

			prompt, ok := yamldata["prompt"]
			if !ok {
				fmt.Fprintf(os.Stderr, "No prompt property found in yaml map for %s skipping\n", subdirentry.Name())
				continue
			}

			skills_registry = append(skills_registry, SkillData{
				Name:        name,
				Description: description,
				Prompt:      prompt,
			})
		}
	}

	if len(skills_registry) == 0 {
		return "", skills_registry, fmt.Errorf("ERR: No skills registered")
	}

	content := "You have access to following skills:\n\n"

	for _, skillentry := range skills_registry {
		content = fmt.Sprintf("%s- %s: %s\n", content, skillentry.Name, skillentry.Description)
	}

	return content, skills_registry, nil
}

func getFinalPromptForSkill(prompt string, skills_data []SkillData) (final_prompt string) {
	var prompt_builder strings.Builder
	arg_start_idx := -1 // either start of arg, start of rest of the prompt, or end
	master_max_args := 0

	// skill through slashes in multi skill have to be consecutive valid skill, or it can be interpreted as arg or prompt
	prompt_parts := strings.Split(prompt, " \t\n")

	for idx, part := range prompt_parts {
		// part could be a skill or arg
		if part[0] == '/' && len(part) > 1 {
			possible_skill_name := strings.Trim(part[1:], " \t\n")
			fmt.Fprintf(os.Stderr, "Checking skill trigger in prompt: %s\n", possible_skill_name)

			is_skill_valid := false

			// check validity, ie. if it matches one of the registered skills
			for _, skilldata := range skills_data {
				cur_reg_skill_name := strings.Trim(skilldata.Name, " \t\n")

				if cur_reg_skill_name != possible_skill_name {
					continue
				}

				// match found
				is_skill_valid = true
				fmt.Fprintf(os.Stderr, "valid registered skill found: %s\n", cur_reg_skill_name)

				// write Prompts replacing the '/' commands, replace args for the overall body
				// (includes all sequential / commands)
				prompt_builder.WriteString(skilldata.Prompt)
				prompt_builder.WriteString("\n")

				// calculate max args and manually replace all occurence of '$n' where n is [0, max_arg]
				max_arg := getSkillBodyNumOfArgs(skilldata.Prompt)

				if max_arg > master_max_args {
					master_max_args = max_arg
				}

				fmt.Fprintf(os.Stderr, "max arg parsed from skill body: %d\n", max_arg)
			}

			if !is_skill_valid {
				// if skill did not match any registered skills, consider as arg or rest of prompt
				arg_start_idx = idx
				break
			}
		} else {
			// if part does not start with / then, consider as arg or rest of prompt
			arg_start_idx = idx
			break
		}
	}

	possible_args := prompt_parts[arg_start_idx:]
	rest_of_prompt := strings.Join(possible_args, " ")

	final_prompt += prompt_builder.String() + "\n" + rest_of_prompt

	for i := range master_max_args + 1 {
		// replace all short hands, like $0, $1 etc
		str_to_replace := fmt.Sprintf("$%d", i)
		if (i + 1) < len(possible_args) {
			final_prompt = strings.ReplaceAll(final_prompt, str_to_replace, possible_args[i])
		}

		// replace all arguments such as $ARGUMENTS[0]
		str_to_replace = fmt.Sprintf("$ARGUMENTS[%d]", i)
		if (i + 1) < len(possible_args) {
			final_prompt = strings.ReplaceAll(final_prompt, str_to_replace, possible_args[i])
		}
	}

	if master_max_args != 0 {
		fmt.Fprintf(os.Stderr, "all args: %s\n", rest_of_prompt)
	}

	final_prompt = strings.ReplaceAll(final_prompt, "$ARGUMENTS", rest_of_prompt)

	return final_prompt
}

func getSkillBodyNumOfArgs(skillbody string) int {
	is_recording := false
	record := ""

	max_arg := 0

	for _, char := range skillbody {
		if char == '$' {
			is_recording = true
			continue
		}

		if (char == ' ' || char == '\n' || char == '\t') && is_recording {
			is_recording = false

			arg_num, err := strconv.Atoi(record)
			if err != nil {
				// ignore error, dont care
				fmt.Fprintf(os.Stderr, "String conv error: %v", err)
				record = ""
				continue
			}

			record = ""

			if arg_num > max_arg {
				max_arg = arg_num
			}
		}

		if is_recording {
			record += string(char)
		}
	}

	return max_arg
}

func runAgentLoop(client openai.Client, prompt string) (exitcode int) {
	// messages array that maintains chat history
	messages := make([]openai.ChatCompletionMessageParamUnion, 100)

	are_skills_available := true
	skill_msg, skills_data, err := parseSkills()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Err reading skill: %v\n", err)
		are_skills_available = false
	}

	msg_len := 1

	final_prompt := prompt

	// initial message with given prompt
	if len(prompt) != 0 && prompt[0] == '/' {
		final_prompt = getFinalPromptForSkill(prompt, skills_data)
	}

	messages[0] = createUserMessage(final_prompt)

	if are_skills_available {
		msg_len = 2
		messages[1] = messages[0]
		messages[0] = createSystemMessage(skill_msg)
	}

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs will appear here!")
	fmt.Fprintf(os.Stderr, "Final prompt %s\n", final_prompt)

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
