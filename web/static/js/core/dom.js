/**
 * @file Provides helpers for creating and clearing DOM elements.
 * @module core/dom
 */

/**
 * Creates a DOM element with optional properties and children.
 * String children are inserted as plain text rather than HTML.
 * Keys starting with data- or aria- are set as HTML attributes.
 *
 * @param {string} tag - The HTML tag name.
 * @param {Object} [props] - Trusted DOM element properties and data/aria attributes.
 * @param {...(Node|string)} children - The child nodes or text.
 * @returns {HTMLElement} The created element.
 * @throws {Error} If props contains innerHTML or outerHTML.
 */
export function el(tag, props = {}, ...children) {
  const element = document.createElement(tag);
  const entries = Object.entries(props);

  for (const [key, value] of entries) {
    if (key === 'innerHTML' || key === 'outerHTML') {
      throw new Error(`${key} is not allowed`);
    }

    if (key.startsWith('data-') || key.startsWith('aria-')) {
      element.setAttribute(key, value);
      continue;
    }

    element[key] = value;
  }

  for (const child of children) {
    if (child instanceof Node) {
      element.appendChild(child);
    } else {
      const text = document.createTextNode('');
      text.textContent = child;
      element.appendChild(text);
    }
  }

  return element;
}

/**
 * Removes all child nodes from an HTML element.
 *
 * @param {HTMLElement} node - The element to clear.
 * @returns {void}
 */
export function clear(node) {
  node.textContent = '';
}
