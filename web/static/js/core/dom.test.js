import { el, clear } from './dom.js';
import { describe, it, expect } from 'vitest';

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
      className: 'container',
    });
    expect(element.className).toBe('container');
  });

  it('sets data attributes', () => {
    const element = el('button', {
      'data-action': 'like',
    });

    expect(element.getAttribute('data-action')).toBe('like');
  });

  it('sets aria attributes', () => {
    const element = el('button', {
      'aria-label': 'Like post',
    });

    expect(element.getAttribute('aria-label')).toBe('Like post');
  });

  it('appends a DOM node as a child', () => {
    const child = document.createElement('span');
    child.textContent = 'Hello';

    const element = el('div', {}, child);

    expect(element.firstChild).toBe(child);
  });

  it('preserves the order of text and DOM node children', () => {
    const child = document.createElement('span');
    child.textContent = 'Maria';

    const element = el('div', {}, 'Hello ', child, '!');

    expect(element.childNodes.length).toBe(3);
    expect(element.childNodes[0].textContent).toBe('Hello ');
    expect(element.childNodes[1]).toBe(child);
    expect(element.childNodes[2].textContent).toBe('!');
  });

  it('treats HTML strings as plain text', () => {
    const content = '<strong>Hello</strong>';
    const element = el('div', {}, content);

    expect(element.textContent).toBe(content);
    expect(element.children.length).toBe(0);
  });

  it('rejects innerHTML properties', () => {
    expect(() => {
      el('div', {
        innerHTML: '<strong>Hello</strong>',
      });
    }).toThrow();
  });

  it('rejects outerHTML properties', () => {
    expect(() => {
      el('div', {
        outerHTML: '<strong>Hello</strong>',
      });
    }).toThrow();
  });
});

describe('clear', () => {
  it('removes all children from a DOM node', () => {
    const element = document.createElement('div');
    const child = document.createElement('span');

    element.appendChild(child);
    element.appendChild(document.createTextNode('Hello'));

    clear(element);

    expect(element.childNodes.length).toBe(0);
  });
});
