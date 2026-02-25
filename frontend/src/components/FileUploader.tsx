import { FileText, UploadCloud, X } from "lucide-react";
import type React from "react";
import { useRef, useState } from "react";
import { useAppStore } from "../store/useAppStore";

export const FileUploader: React.FC = () => {
	const { selectedFile, setSelectedFile } = useAppStore();
	const [isDragging, setIsDragging] = useState(false);
	const fileInputRef = useRef<HTMLInputElement>(null);

	const handleDragOver = (e: React.DragEvent) => {
		e.preventDefault();
		setIsDragging(true);
	};

	const handleDragLeave = (e: React.DragEvent) => {
		e.preventDefault();
		setIsDragging(false);
	};

	const handleDrop = (e: React.DragEvent) => {
		e.preventDefault();
		setIsDragging(false);
		if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
			const file = e.dataTransfer.files[0];
			if (file.name.endsWith(".md")) {
				setSelectedFile(file);
			} else {
				alert("Please select a .md file");
			}
		}
	};

	const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
		if (e.target.files && e.target.files.length > 0) {
			setSelectedFile(e.target.files[0]);
		}
	};

	if (selectedFile) {
		return (
			<div className="flex items-center justify-between p-5 bg-white/5 border border-white/10 rounded-2xl transition-all shadow-xl group animate-in zoom-in-95 duration-300">
				<div className="flex items-center gap-4">
					<div className="p-3 bg-primary/10 rounded-xl group-hover:bg-primary/20 transition-colors">
						<FileText className="w-6 h-6 text-primary" />
					</div>
					<div>
						<p className="text-sm font-bold text-white">{selectedFile.name}</p>
						<p className="text-xs text-slate-400 font-medium">
							{(selectedFile.size / 1024).toFixed(1)} KB • Ready to convert
						</p>
					</div>
				</div>
				<button
					type="button"
					onClick={() => setSelectedFile(null)}
					className="p-2.5 text-slate-500 hover:text-red-400 hover:bg-red-500/10 rounded-xl transition-all transform hover:rotate-90"
					title="Remove file"
				>
					<X className="w-5 h-5" />
				</button>
			</div>
		);
	}

	return (
		// biome-ignore lint/a11y/useSemanticElements: drag and drop area needs to be a block container
		<div
			role="button"
			tabIndex={0}
			onDragOver={handleDragOver}
			onDragLeave={handleDragLeave}
			onDrop={handleDrop}
			onClick={() => fileInputRef.current?.click()}
			onKeyDown={(e) => {
				if (e.key === "Enter" || e.key === " ") {
					e.preventDefault();
					fileInputRef.current?.click();
				}
			}}
			className={`relative w-full border-2 border-dashed rounded-[2rem] p-12 flex flex-col items-center justify-center cursor-pointer transition-all duration-500 group
        ${
					isDragging
						? "border-primary bg-primary/10 scale-[0.98] shadow-2xl shadow-primary/20"
						: "border-white/10 hover:border-white/20 hover:bg-white/5 bg-transparent"
				}`}
		>
			<input
				type="file"
				ref={fileInputRef}
				onChange={handleFileChange}
				accept=".md,text/markdown"
				className="hidden"
			/>

			<div
				className={`p-5 rounded-3xl mb-4 transition-all duration-500 transform group-hover:-translate-y-1
        ${
					isDragging
						? "bg-primary text-white scale-110 rotate-12"
						: "bg-slate-800 text-slate-400 group-hover:bg-primary/20 group-hover:text-primary"
				}`}
			>
				<UploadCloud className="w-10 h-10" />
			</div>

			<h3 className="text-xl font-bold text-white mb-2">Drop your Markdown</h3>
			<p className="text-sm text-slate-500 text-center max-w-xs font-medium">
				Drag and drop your{" "}
				<code className="text-primary font-bold bg-primary/10 px-1.5 py-0.5 rounded font-mono">
					.md
				</code>{" "}
				file here, or click to browse files
			</p>
		</div>
	);
};
