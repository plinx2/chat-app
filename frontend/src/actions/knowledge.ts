"use server";

import { apiClient } from "@/lib/api-client";
import { revalidatePath } from "next/cache";
import { handleError } from "@/lib/error";
import type {
  ActionResult,
  ListKnowledgeResponseBody,
  GetKnowledgeResponseBody,
  CreateKnowledgeResponseBody,
  UpdateKnowledgeResponseBody,
} from "@/types";

export async function createKnowledge(
  title: string,
  content: string,
  tags: string[] | null,
): Promise<ActionResult<CreateKnowledgeResponseBody>> {
  try {
    const { data, error } = await apiClient.POST("/api/knowledge", {
      body: {
        title,
        content,
        tags,
      },
    });

    if (error) {
      console.error(error);
      throw new Error(error.detail || "Failed to create knowledge");
    }

    revalidatePath("/");
    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to create knowledge:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function listKnowledge(
  tags?: string[] | null,
  page = 1,
  limit = 30,
): Promise<ActionResult<ListKnowledgeResponseBody>> {
  try {
    const { data, error } = await apiClient.GET("/api/knowledge", {
      params: {
        query: {
          tags,
          page,
          limit,
        },
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to list knowledge");
    }

    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to list knowledge:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function getKnowledge(
  id: string,
): Promise<ActionResult<GetKnowledgeResponseBody>> {
  try {
    const { data, error } = await apiClient.GET("/api/knowledge/{id}", {
      params: {
        path: {
          id,
        },
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to get knowledge");
    }

    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to get knowledge:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function updateKnowledge(
  id: string,
  title: string,
  content: string,
  tags: string[] | null,
): Promise<ActionResult<UpdateKnowledgeResponseBody>> {
  try {
    const { data, error } = await apiClient.PUT("/api/knowledge/{id}", {
      params: {
        path: {
          id,
        },
      },
      body: {
        knowledge: {
          id,
          title,
          content,
          tags,
          // これらのフィールドはサーバー側で設定されるため、ダミー値を入れておく
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString(),
        },
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to update knowledge");
    }

    revalidatePath("/");
    return { success: true, data: data! };
  } catch (error) {
    console.error("Failed to update knowledge:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}

export async function deleteKnowledge(id: string): Promise<ActionResult<void>> {
  try {
    const { error } = await apiClient.DELETE("/api/knowledge/{id}", {
      params: {
        path: {
          id,
        },
      },
    });

    if (error) {
      throw new Error(error.detail || "Failed to delete knowledge");
    }

    revalidatePath("/");
    return { success: true, data: undefined };
  } catch (error) {
    console.error("Failed to delete knowledge:", error);
    return {
      success: false,
      error: handleError(error),
    };
  }
}
