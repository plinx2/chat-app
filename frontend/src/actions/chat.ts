"use server";

import { apiClient } from "@/lib/api-client";
import { revalidatePath } from "next/cache";
import { handleError } from "@/lib/error";
import type {
  ActionResult,
  ListSessionsResponseBody,
  GetSessionResponseBody,
  CreateSessionResponseBody,
  SendMessageResponseBody,
  ListMessagesResponseBody,
} from "@/types";

export async function createSession(
  query: string,
): Promise<ActionResult<CreateSessionResponseBody>> {
  try {
    const { data, error } = await apiClient.POST("/api/chat/sessions", {
      body: {
        query,
        files: null,
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to create session");
    }

    revalidatePath("/");
    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to create session:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function listSessions(
  page = 1,
  limit = 10,
): Promise<ActionResult<ListSessionsResponseBody>> {
  try {
    const { data, error } = await apiClient.GET("/api/chat/sessions", {
      params: {
        query: {
          page,
          limit,
        },
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to list sessions");
    }

    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to list sessions:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function getSession(
  id: string,
): Promise<ActionResult<GetSessionResponseBody>> {
  try {
    const { data, error } = await apiClient.GET("/api/chat/sessions/{id}", {
      params: {
        path: {
          id,
        },
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to get session");
    }

    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to get session:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function deleteSession(id: string): Promise<ActionResult<void>> {
  try {
    const { error } = await apiClient.DELETE("/api/chat/sessions/{id}", {
      params: {
        path: {
          id,
        },
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to delete session");
    }

    revalidatePath("/");
    return { success: true, data: undefined };
  } catch (error) {
    console.error("Failed to delete session:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function sendMessage(
  sessionId: string,
  content: string,
): Promise<ActionResult<SendMessageResponseBody>> {
  try {
    const { data, error } = await apiClient.POST(
      "/api/chat/sessions/{id}/messages",
      {
        params: {
          path: {
            id: sessionId,
          },
        },
        body: {
          content,
          files: null,
        },
      },
    );

    if (error) {
      throw new Error(error.detail || "Failed to send message");
    }

    revalidatePath("/");
    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to send message:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function getMessages(
  sessionId: string,
  page = 1,
  limit = 100,
): Promise<ActionResult<ListMessagesResponseBody>> {
  try {
    const { data, error } = await apiClient.GET(
      "/api/chat/sessions/{id}/messages",
      {
        params: {
          path: {
            id: sessionId,
          },
          query: {
            page,
            limit,
          },
        },
      },
    );

    if (error) {
      throw new Error(error.detail || "Failed to get messages");
    }

    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to get messages:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}
