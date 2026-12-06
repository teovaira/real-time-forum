/**
 * @file Shared test fixtures based on the golden JSON contracts.
 * @module testing/fixtures
 */

import { fileURLToPath } from "node:url";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";

/**
 * Loads and parses a golden JSON contract.
 * @param {string} name - Contract filename without the .json extension.
 * @returns {*} The parsed contract data.
 * @throws {Error} If the contract file cannot be read.
 * @throws {SyntaxError} If the contract contains invalid JSON.
 */
export function loadContract(name) {
  const path = fileURLToPath(import.meta.url);
  const directory = dirname(path);
  const file = join(directory, "../../testdata/contracts", `${name}.json`);
  const jsonStr = readFileSync(file, "utf-8");
  const jsonObj = JSON.parse(jsonStr);
  return jsonObj;
}

/**
 * Creates a category fixture using golden contract defaults.
 * @param {object} [override={}] - Properties to override.
 * @returns {object} A new category fixture.
 */
export function makeCategory(override = {}) {
  const category = loadContract("category");
  return {
    ...category,
    ...override,
  };
}

/**
 * Creates a post fixture using golden contract defaults.
 * @param {object} [override={}] - Properties to override.
 * @returns {object} A new post fixture.
 */
export function makePost(override = {}) {
  const post = loadContract("post");
  return {
    ...post,
    ...override,
  };
}

/**
 * Creates a comment fixture using golden contract defaults.
 * @param {object} [override={}] - Properties to override.
 * @returns {object} A new comment fixture.
 */
export function makeComment(override = {}) {
  const comment = loadContract("comment");
  return {
    ...comment,
    ...override,
  };
}

/**
 * Creates a self-user fixture using golden contract defaults.
 * @param {object} [override={}] - Properties to override.
 * @returns {object} A new self-user fixture.
 */
export function makeSelfUser(override = {}) {
  const selfUser = loadContract("self-user");
  return {
    ...selfUser,
    ...override,
  };
}

/**
 * Creates a chat user fixture using golden contract defaults.
 * @param {object} [override={}] - Properties to override.
 * @returns {object} A new chat user fixture.
 */
export function makeChatUser(override = {}) {
  const chatUser = loadContract("chat-user");
  return {
    ...chatUser,
    ...override,
  };
}

/**
 * Creates a message fixture using golden contract defaults.
 * @param {object} [override={}] - Properties to override.
 * @returns {object} A new message fixture.
 */
export function makeMessage(override = {}) {
  const message = loadContract("message");
  return {
    ...message,
    ...override,
  };
}
