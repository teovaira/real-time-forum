import { readFileSync } from "node:fs";
export function loadContract(name) {
  const file = new URL(
    `../../testdata/contracts/${name}.json`,
    import.meta.url,
  );
  const jsonStr = readFileSync(file, "utf-8");
  const jsonObj = JSON.parse(jsonStr);
  return jsonObj;
}
export function makeCategory(override = {}) {
  const category = loadContract("category");
  return {
    ...category,
    ...override,
  };
}
export function makePost(override = {}) {
  const post = loadContract("post");
  return {
    ...post,
    ...override,
  };
}
export function makeComment(override = {}) {
  const comment = loadContract("comment");
  return {
    ...comment,
    ...override,
  };
}
export function makeSelfUser(override = {}) {
  const selfUser = loadContract("selfUser");
  return {
    ...selfUser,
    ...override,
  };
}
export function makeChatUser(override = {}) {
  const chatUser = loadContract("chat-user");
  return {
    ...chatUser,
    ...override,
  };
}
export function makeMessage(override = {}) {
  const message = loadContract("message");
  return {
    ...message,
    ...override,
  };
}
