import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import App from "./App";

test("renders hello world", () => {
	render(<App />);
	const linkElement = screen.getByText(/Hello World/i);
	expect(linkElement).toBeInTheDocument();
});
