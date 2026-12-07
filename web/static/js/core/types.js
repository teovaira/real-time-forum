/**
 * @file Defines shared data types for API responses, authentication, content, chat, and application state.
 * @module core/types
 */
/**
 * @typedef {Object} SelfUser
 * @property {number} id
 * @property {string} nickname
 * @property {string} email
 * @property {string} firstName
 * @property {string} lastName
 * @property {number} age
 * @property {'male' | 'female' | 'other'} gender
 */

/**
 * @typedef {Object} RegisterInput
 * @property {string} nickname
 * @property {number} age
 * @property {'male' | 'female' | 'other'} gender
 * @property {string} firstName
 * @property {string} lastName
 * @property {string} email
 * @property {string} password
 */

/**
 * @typedef {Object} Category
 * @property {number} id
 * @property {string} name
 * @property {'demographic' | 'genre' | 'theme' | 'discussion'} kind
 */

/**
 * @typedef {Object} Post
 * @property {number} id
 * @property {number} userId
 * @property {string} author
 * @property {string} title
 * @property {string} body
 * @property {string} createdAt
 * @property {Category[]} categories
 * @property {number} likes
 * @property {number} dislikes
 * @property {number} commentCount
 * @property {1 | -1 | 0} myReaction
 */

/**
 * @typedef {Object} Comment
 * @property {number} id
 * @property {number} postId
 * @property {number} userId
 * @property {string} author
 * @property {string} body
 * @property {string} createdAt
 * @property {number} likes
 * @property {number} dislikes
 * @property {1 | -1 | 0} myReaction
 */

/**
 * @typedef {Object} ReactionState
 * @property {number} likes
 * @property {number} dislikes
 * @property {1 | -1 | 0} myReaction
 */

/**
 * @typedef {Object} ChatUser
 * @property {number} id
 * @property {string} nickname
 * @property {boolean} online
 * @property {string | null} lastMessageAt
 * @property {number | null} lastMessageId
 * @property {number} unreadCount
 */

/**
 * @typedef {Object} Message
 * @property {number} id
 * @property {number} senderId
 * @property {string} senderNickname
 * @property {number} receiverId
 * @property {string} body
 * @property {string | null} imageUrl
 * @property {string} createdAt
 */

/**
 * @typedef {Object} WsFrame
 * @property {'message.send' | 'message.new' | 'presence.update' | 'error'} type
 * @property {Object} data
 */

/**
 * @typedef {'bad_request' | 'validation_failed' | 'unauthorized' | 'invalid_credentials' | 'forbidden' | 'not_found' | 'conflict' | 'internal_error'} ErrorCode
 */

/**
 * @typedef {Object} ErrorEnvelope
 * @property {Object} error
 * @property {ErrorCode} error.code
 * @property {string} error.message
 * @property {Object.<string, string>} [error.fields]
 */

/**
 * @typedef {Object} ConversationState
 * @property {Message[]} messages
 * @property {boolean} hasMore
 * @property {boolean} loading
 */

/**
 * @typedef {Object} StoreState
 * @property {SelfUser | null} currentUser
 * @property {ChatUser[]} chatUsers
 * @property {number | null} activeChatUserId
 * @property {Object.<number, ConversationState>} conversations
 * @property {'connecting' | 'open' | 'reconnecting' | 'ended'} wsStatus
 */

export {};
