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
		<div className="min-h-screen bg-slate-950 text-slate-200 font-sans selection:bg-primary/30 antialiased">
			{/* Header */}
			<header className="fixed top-0 w-full border-b border-white/5 bg-slate-900/40 backdrop-blur-xl z-20">
				<div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4 flex items-center justify-between">
					<div className="flex items-center gap-3 group cursor-default">
						<div className="bg-primary p-2 rounded-xl shadow-lg shadow-primary/20 group-hover:shadow-primary/40 transition-shadow">
							<FileText className="w-5 h-5 text-white" />
						</div>
						<h1 className="text-xl font-bold tracking-tight text-white">
							Markdown
							<span className="text-primary group-hover:text-blue-400 transition-colors">
								PDF
							</span>
						</h1>
					</div>

					<button
						type="button"
						onClick={handleGeneratePdf}
						disabled={isConvertDisabled}
						className={`
              flex items-center gap-2 px-6 py-2.5 rounded-xl font-semibold transition-all duration-300
              ${
								isConvertDisabled
									? "bg-slate-800/50 text-slate-500 cursor-not-allowed border border-white/5"
									: "bg-primary hover:bg-blue-600 text-white shadow-lg shadow-primary/20 hover:shadow-primary/40 hover:-translate-y-0.5 active:translate-y-0 active:scale-95"
							}
            `}
					>
						{isLoading ? (
							<RefreshCw className="w-4 h-4 animate-spin" />
						) : (
							<FileDown className="w-4 h-4 group-hover:translate-y-0.5 transition-transform" />
						)}
						{isLoading ? "Generating document..." : "Generate PDF"}
					</button>
				</div>
			</header>

			{/* Main Content */}
			<main className="pt-28 pb-12 px-4 sm:px-6 lg:px-8 max-w-7xl mx-auto min-h-screen flex flex-col">
				{error && (
					<div className="mb-8 bg-red-500/10 border border-red-500/20 text-red-400 px-5 py-4 rounded-2xl flex items-center justify-between backdrop-blur-sm animate-in fade-in slide-in-from-top-4 duration-300">
						<div className="flex items-center gap-3">
							<span className="w-2 h-2 rounded-full bg-red-500 animate-pulse" />
							<p className="text-sm font-medium">{error}</p>
						</div>
						<button
							type="button"
							onClick={() => setError(null)}
							className="text-red-400 hover:text-red-300 p-1.5 hover:bg-red-500/10 rounded-lg transition-colors"
						>
							✕
						</button>
					</div>
				)}

				<div className="grid grid-cols-1 lg:grid-cols-2 gap-10 flex-1 h-full">
					{/* Left Column: Upload */}
					<div className="flex flex-col gap-6 animate-in fade-in slide-in-from-left-4 duration-500">
						<div className="bg-slate-900/40 border border-white/5 p-8 rounded-[2rem] shadow-2xl backdrop-blur-sm">
							<h2 className="text-xl font-bold text-white mb-6">
								Input Source
							</h2>
							<FileUploader />

							<div className="mt-8 pt-8 border-t border-white/5">
								<h3 className="text-sm font-semibold text-slate-400 mb-4 uppercase tracking-wider">
									How it works
								</h3>
								<ul className="text-sm text-slate-500 space-y-4">
									<li className="flex gap-3">
										<span className="text-primary font-bold">01</span>
										<span>
											Upload a{" "}
											<code className="text-blue-400 bg-blue-400/10 px-1.5 py-0.5 rounded font-mono">
												.md
											</code>{" "}
											file or paste your text into the editor.
										</span>
									</li>
									<li className="flex gap-3">
										<span className="text-primary font-bold">02</span>
										<span>
											Format using GitHub Flavored Markdown for tables, lists,
											and code blocks.
										</span>
									</li>
									<li className="flex gap-3">
										<span className="text-primary font-bold">03</span>
										<span>
											Click "Generate PDF" to receive a highly polished
											document.
										</span>
									</li>
								</ul>
							</div>
						</div>
					</div>

					{/* Right Column: Editor */}
					<div className="flex flex-col flex-1 min-h-[600px] bg-slate-900/40 border border-white/5 rounded-[2rem] shadow-2xl backdrop-blur-sm p-1 relative overflow-hidden group animate-in fade-in slide-in-from-right-4 duration-500">
						<Editor />
					</div>
				</div>
			</main>
		</div>
	);
}

export default App;
