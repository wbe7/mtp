import { create } from "zustand";

interface AppState {
	markdownText: string;
	selectedFile: File | null;
	isLoading: boolean;
	error: string | null;
	setMarkdownText: (text: string) => void;
	setSelectedFile: (file: File | null) => void;
	setIsLoading: (isLoading: boolean) => void;
	setError: (error: string | null) => void;
	reset: () => void;
}

const DEFAULT_MARKDOWN =
	"# Welcome to Markdown to PDF\n\nWrite your *Markdown* here...";

export const useAppStore = create<AppState>()((set) => ({
	markdownText: DEFAULT_MARKDOWN,
	selectedFile: null,
	isLoading: false,
	error: null,
	setMarkdownText: (text) => set({ markdownText: text }),
	setSelectedFile: (file) => set({ selectedFile: file }),
	setIsLoading: (isLoading) => set({ isLoading }),
	setError: (error) => set({ error }),
	reset: () =>
		set({
			markdownText: DEFAULT_MARKDOWN,
			selectedFile: null,
			isLoading: false,
			error: null,
		}),
}));
