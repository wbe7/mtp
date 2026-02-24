import type React from "react";
import { useAppStore } from "../store/useAppStore";

export const Editor: React.FC = () => {
	const { markdownText, setMarkdownText, selectedFile } = useAppStore();

	// If a file is selected, the editor shows it's disabled or just shows the file name.
	// For better UX, let's just make it read-only if there's a file, or hide it.

	if (selectedFile) {
		return (
			<div className="flex flex-col h-full w-full bg-slate-800/50 rounded-xl border border-slate-700 p-6 items-center justify-center">
				<p className="text-slate-400">
					Editing disabled while file is selected.
				</p>
				<p className="mt-2 text-primary font-medium">{selectedFile.name}</p>
			</div>
		);
	}

	return (
		<div className="flex flex-col h-full w-full">
			<div className="bg-slate-800/80 px-4 py-2 rounded-t-xl border border-slate-700 border-b-0 flex items-center justify-between">
				<span className="text-sm font-medium text-slate-300">
					Markdown Editor
				</span>
			</div>
			<textarea
				className="w-full h-full min-h-[400px] resize-none bg-slate-900 border border-slate-700 p-4 rounded-b-xl text-slate-200 focus:outline-none focus:border-primary focus:ring-1 focus:ring-primary transition-colors font-mono text-sm leading-relaxed"
				value={markdownText}
				onChange={(e) => setMarkdownText(e.target.value)}
				placeholder="Write your markdown here..."
				spellCheck="false"
			/>
		</div>
	);
};
