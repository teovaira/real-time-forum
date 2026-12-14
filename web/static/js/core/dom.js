/* eslint-disable no-unused-vars -- Temporary module stub. */

/**
 * @file Provides helpers for creating and clearing DOM elements.
 * @module core/dom
 */

/**
 * Creates a DOM element with optional properties and children.
 * @param {string} tag - The HTML tag name.
 * @param {Object} [props] - The element properties.
 * @param {...(Node|string)} children - The child nodes or text.
 * @returns {HTMLElement} The created element.
 */
export function el(tag, props = {}, ...children)  {
    const element = document.createElement(tag);
    const entries = Object.entries(props);

    for (const [key, value] of entries) {

      if (key === 'innerHTML') {
      throw new Error('innerHTML is not allowed');
      }
      element[key] = value
    }

    for (const child of children) {
      if (child instanceof Node) {
        element.appendChild(child);
      }else {
        const text = document.createTextNode('');
        text.textContent = child;
        element.appendChild(text)
      }
    }

    return element
};

/**
 * Removes all children from a DOM node.
 * @param {Node} node - The node to clear.
 * @returns {void}
 */
export function clear(node) {
  throw new Error('not implemented');
}
