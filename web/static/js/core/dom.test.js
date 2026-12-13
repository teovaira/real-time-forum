import { el } from "./dom.js";
import { describe, it, expect } from "vitest";

describe('el', () => {
    it('creates an element with the given tag', () => {
        const element = el('div');
        expect(element.tagName).toBe('DIV');
    });

    it('sets text content', () => {
        const element = el('p', {}, 'Hello world');
        expect(element.textContent).toBe('Hello world');
    });

    it('sets element properties', () => {
        const element = el('div', {
            className: 'container'
        });
        expect(element.className).toBe('container');
    });

    it('appends a DOM node as a child', () => {
        const child = document.createElement('span');
        child.textContent = 'Hello';

        const element = el('div', {}, child);

        expect(element.firstChild).toBe(child);
    });
});