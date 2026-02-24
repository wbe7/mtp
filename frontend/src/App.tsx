import { FileDown, FileText, RefreshCw } from "lucide-react";
import { Editor } from "./components/Editor";
import { FileUploader } from "./components/FileUploader";
import { useAppStore } from "./store/useAppStore";
import {
	downloadBlobAsPdf,
	uploadFileForConvert,
	uploadMarkdownForConvert,
} from "./utils/api";

function App() {
	const {
		markdownText,
		selectedFile,
		isLoading,
		error,
		setIsLoading,
		setError,
	} = useAppStore();

	const handleGeneratePdf = async () => {
		setIsLoading(true);
		setError(null);
		try {
			let blob: Blob;
			if (selectedFile) {
				blob = await uploadFileForConvert(selectedFile);
			} else {
				blob = await uploadMarkdownForConvert(markdownText);
			}
			const filename = selectedFile
				? selectedFile.name.replace(".md", ".pdf")
				: "document.pdf";
			downloadBlobAsPdf(blob, filename);
		} catch (err: unknown) {
			if (err instanceof Error) {
				setError(err.message || "An error occurred during conversion");
			} else {
				setError("An unknown error occurred during conversion");
			}
		} finally {
			setIsLoading(false);
		}
	};

	const isConvertDisabled =
		isLoading || (!selectedFile && markdownText.trim() === "");

	return (
		<div className="min-h-screen bg-slate-950 text-slate-200 font-sans selection:bg-primary/30">
			{/* Header */}
			<header className="fixed top-0 w-full border-b border-slate-800 bg-slate-900/50 backdrop-blur-md z-10 transition-colors">
				<div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex items-center justify-between">
					<div className="flex items-center gap-3">
						<div className="bg-primary p-2 rounded-xl shadow-lg shadow-primary/20">
							<FileText className="w-5 h-5 text-white" />
						</div>
						<h1 className="text-xl font-semibold tracking-tight text-white">
							Markdown<span className="text-primary">PDF</span>
						</h1>
					</div>

					<button
						type="button"
						onClick={handleGeneratePdf}
						disabled={isConvertDisabled}
						className={`
              flex items-center gap-2 px-5 py-2 rounded-xl font-medium transition-all duration-300
              ${
								isConvertDisabled
									? "bg-slate-800 text-slate-500 cursor-not-allowed"
									: "bg-primary hover:bg-primary/90 text-white shadow-lg shadow-primary/20 hover:shadow-primary/40 hover:-translate-y-0.5 active:translate-y-0"
							}
            `}
					>
						{isLoading ? (
							<RefreshCw className="w-4 h-4 animate-spin" />
						) : (
							<FileDown className="w-4 h-4" />
						)}
						{isLoading ? "Generating..." : "Generate PDF"}
					</button>
				</div>
			</header>

			{/* Main Content */}
			<main className="pt-24 pb-12 px-4 sm:px-6 lg:px-8 max-w-7xl mx-auto min-h-screen flex flex-col">
				{error && (
					<div className="mb-6 bg-red-500/10 border border-red-500/20 text-red-400 px-4 py-3 rounded-xl flex items-center justify-between">
						<p className="text-sm">{error}</p>
						<button
							type="button"
							onClick={() => setError(null)}
							className="text-red-400 hover:text-red-300 p-1"
						>
							✕
						</button>
					</div>
				)}

				<div className="grid grid-cols-1 lg:grid-cols-2 gap-8 flex-1">
					{/* Left Column: Upload */}
					<div className="flex flex-col gap-6">
						<div className="bg-slate-900/50 border border-slate-800 p-6 rounded-2xl shadow-xl">
							<h2 className="text-lg font-semibold text-white mb-4">
								Input Source
							</h2>
							<FileUploader />

							<div className="mt-6 pt-6 border-t border-slate-800">
								<h3 className="text-sm font-medium text-slate-400 mb-2">
									Instructions
								</h3>
								<ul className="text-sm text-slate-500 space-y-2">
									<li>
										• Upload a{" "}
										<code className="text-primary bg-primary/10 px-1 py-0.5 rounded">
											.md
										</code>{" "}
										file using the zone above
									</li>
									<li>• Or type directly into the editor on the right</li>
									<li>
										• We support GitHub Flavored Markdown (tables, checkboxes)
									</li>
								</ul>
							</div>
						</div>
					</div>

					{/* Right Column: Editor */}
					<div className="flex flex-col flex-1 min-h-[500px] bg-slate-900/50 border border-slate-800 rounded-2xl shadow-xl p-1 relative overflow-hidden group">
						<Editor />
					</div>
				</div>
			</main>
		</div>
	);
}

export default App;
