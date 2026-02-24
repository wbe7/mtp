export const uploadFileForConvert = async (file: File): Promise<Blob> => {
	const formData = new FormData();
	formData.append("file", file);

	const response = await fetch("/api/convert", {
		method: "POST",
		body: formData,
	});

	if (!response.ok) {
		const errorText = await response.text();
		throw new Error(`Failed to convert file: ${errorText}`);
	}

	return response.blob();
};

export const uploadMarkdownForConvert = async (
	markdown: string,
): Promise<Blob> => {
	const response = await fetch("/api/convert", {
		method: "POST",
		headers: {
			"Content-Type": "application/json",
		},
		body: JSON.stringify({ markdown }),
	});

	if (!response.ok) {
		const errorText = await response.text();
		throw new Error(`Failed to convert markdown: ${errorText}`);
	}

	return response.blob();
};

export const downloadBlobAsPdf = (blob: Blob, filename = "document.pdf") => {
	const url = window.URL.createObjectURL(blob);
	const a = document.createElement("a");
	a.href = url;
	a.download = filename;
	document.body.appendChild(a);
	a.click();
	document.body.removeChild(a);
	window.URL.revokeObjectURL(url);
};
