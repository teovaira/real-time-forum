import { el } from "./dom.js";
import { describe, it, expect } from "vitest";

describe('el', () => {
    it('creates an element with the given tag', () => {
        const element = el("div");
        expect (element.tagName).toBe('DIV');
    });

    it('sets text content', () => {
        const element =el('p', {}, 'Hello world')
        expect (element.textContent).toBe('Hello world')
    })
});