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
			<div className="flex items-center justify-between p-4 bg-slate-800/80 border border-slate-700 rounded-xl transition-all shadow-sm">
				<div className="flex items-center gap-3">
					<div className="p-2 bg-primary/20 rounded-lg">
						<FileText className="w-6 h-6 text-primary" />
					</div>
					<div>
						<p className="text-sm font-medium text-slate-200">
							{selectedFile.name}
						</p>
						<p className="text-xs text-slate-400">
							{(selectedFile.size / 1024).toFixed(1)} KB
						</p>
					</div>
				</div>
				<button
					type="button"
					onClick={() => setSelectedFile(null)}
					className="p-2 text-slate-400 hover:text-red-400 hover:bg-slate-700/50 rounded-lg transition-colors"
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
			className={`relative w-full border-2 border-dashed rounded-xl p-8 flex flex-col items-center justify-center cursor-pointer transition-all duration-200 group
        ${isDragging ? "border-primary bg-primary/5" : "border-slate-700 hover:border-slate-500 hover:bg-slate-800/50 bg-slate-800/20"}`}
		>
			<input
				type="file"
				ref={fileInputRef}
				onChange={handleFileChange}
				accept=".md,text/markdown"
				className="hidden"
			/>

			<div
				className={`p-4 rounded-full mb-3 transition-colors duration-200
        ${isDragging ? "bg-primary/20 text-primary" : "bg-slate-800 text-slate-400 group-hover:bg-slate-700 group-hover:text-slate-300"}`}
			>
				<UploadCloud className="w-8 h-8" />
			</div>

			<h3 className="text-lg font-medium text-slate-200 mb-1">
				Upload a Markdown File
			</h3>
			<p className="text-sm text-slate-400 text-center">
				Drag and drop your{" "}
				<code className="text-primary font-mono bg-primary/10 px-1 py-0.5 rounded">
					.md
				</code>{" "}
				file here, or click to browse
			</p>
		</div>
	);
};
