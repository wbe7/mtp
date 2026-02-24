import { beforeEach, describe, expect, it } from "vitest";
import { useAppStore } from "./useAppStore";

describe("useAppStore", () => {
	// Reset the store before each test to ensure a clean state
	beforeEach(() => {
		useAppStore.getState().reset();
	});

	it("should initialize with default values", () => {
		const state = useAppStore.getState();
		expect(state.markdownText).toContain("# Welcome to Markdown to PDF");
		expect(state.selectedFile).toBeNull();
		expect(state.isLoading).toBe(false);
		expect(state.error).toBeNull();
	});

	it("should update markdown text", () => {
		const store = useAppStore.getState();
		store.setMarkdownText("## New Heading");
		expect(useAppStore.getState().markdownText).toBe("## New Heading");
	});

	it("should update selected file", () => {
		const store = useAppStore.getState();
		const mockFile = new File(["test content"], "test.md", {
			type: "text/markdown",
		});
		store.setSelectedFile(mockFile);
		expect(useAppStore.getState().selectedFile).toBe(mockFile);
	});

	it("should update isLoading state", () => {
		const store = useAppStore.getState();
		store.setIsLoading(true);
		expect(useAppStore.getState().isLoading).toBe(true);
	});

	it("should update error state", () => {
		const store = useAppStore.getState();
		store.setError("Network Error");
		expect(useAppStore.getState().error).toBe("Network Error");
	});

	it("should reset state correctly", () => {
		const store = useAppStore.getState();

		// Modify states
		store.setMarkdownText("Changed text");
		store.setSelectedFile(new File([], "a.md"));
		store.setIsLoading(true);
		store.setError("Some error");

		// Call reset
		useAppStore.getState().reset();

		const resetState = useAppStore.getState();
		expect(resetState.markdownText).toContain("# Welcome");
		expect(resetState.selectedFile).toBeNull();
		expect(resetState.isLoading).toBe(false);
		expect(resetState.error).toBeNull();
	});
});
