package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"ai_agent_tools_mcp/internal/agent"
	"ai_agent_tools_mcp/internal/config"
	"ai_agent_tools_mcp/internal/domain/airline"
	"ai_agent_tools_mcp/internal/llm"
	"ai_agent_tools_mcp/internal/prompts"
	projecttools "ai_agent_tools_mcp/internal/tools"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if err := run(ctx, cfg); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, cfg config.Config) error {
	switch cfg.DemoMode {
	case config.DemoModeMinimal:
		return runMinimalExample(ctx, cfg)
	case config.DemoModeLibrary:
		return runLibraryExample(ctx, cfg)
	case config.DemoModeAll:
		if err := runMinimalExample(ctx, cfg); err != nil {
			return err
		}

		fmt.Println()
		return runLibraryExample(ctx, cfg)
	default:
		return fmt.Errorf("unknown demo mode %q", cfg.DemoMode)
	}
}

func runMinimalExample(ctx context.Context, cfg config.Config) error {
	printSection("Минимальный учебный пример")

	registry := projecttools.NewRegistry(projecttools.NewMultiplyTool())
	manualAgent := agent.NewManualAgent(
		llm.NewNativeClient(cfg),
		registry,
		prompts.ManualJSONLoop(registry.ManualDescription()),
		cfg.MaxSteps,
	)

	question := "Сколько будет 17 * 23?"
	answer, err := manualAgent.Run(ctx, question)
	if err != nil {
		return err
	}

	fmt.Printf("Пользователь: %s\n", question)
	fmt.Printf("Ассистент: %s\n", answer)
	return nil
}

func runLibraryExample(ctx context.Context, cfg config.Config) error {
	printSection("Библиотечный airline-пример")

	model, err := llm.NewLangChainClient(cfg)
	if err != nil {
		return err
	}

	repo := airline.NewInMemoryRepository()
	confirmations := airline.NewCancellationState()
	registry := projecttools.NewRegistry(airline.NewTools(repo, confirmations.ConsumeApproval)...)
	chat := agent.NewChatSession(model, prompts.AirlineSystemPrompt(), registry, cfg.MaxSteps)

	turns := []string{
		"Найди рейсы из HEL в AMS на 2026-02-22.",
		"Что находится в бронировании BKG-123?",
		"Отмени бронирование BKG-123.",
		"Да, подтверждаю отмену.",
	}

	for _, turn := range turns {
		confirmations.ObserveUserTurn(turn)

		fmt.Printf("Пользователь: %s\n", turn)
		answer, err := chat.Ask(ctx, turn)
		if err != nil {
			return err
		}
		fmt.Printf("Ассистент: %s\n\n", answer)
	}

	return nil
}

func printSection(title string) {
	border := strings.Repeat("=", len(title)+8)
	fmt.Println(border)
	fmt.Printf("=== %s ===\n", title)
	fmt.Println(border)
}
