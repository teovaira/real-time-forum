/**
 * @file Provides helpers for creating and clearing DOM elements.
 * @module core/dom
 */
/**
 * Creates a DOM element with optional properties and children.
 *
 * Supports trusted DOM properties and explicit data-* and aria-* attributes.
 * The dataset object is not supported.
 *
 * Children must be strings or DOM nodes.
 * String children are inserted as plain text rather than HTML.
 * Arrays must be spread into individual children.
 * Boolean children are not supported.
 *
 * @param {string} tag - The HTML tag name.
 * @param {Object} [props] - Trusted DOM properties and data/aria attributes.
 * @param {...(Node|string)} children - The child nodes or text.
 * @returns {HTMLElement} The created element.
 * @throws {Error} If props contains innerHTML or outerHTML.
 *
 * @example
 * el('button', { 'data-action': 'like', 'aria-label': 'Like post' });
 *
 * @example
 * el('ul', {}, ...items);
 *
 * @example
 * el('div', {}, ...(isOwner ? [deleteButton] : []));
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
