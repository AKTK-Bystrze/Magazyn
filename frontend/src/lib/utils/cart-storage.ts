import { z } from "zod";
import type { CartState } from "@/types/reservation-cart.types";
import { cartStateSchema } from "@/lib/validators/cart.validator";
import { STORAGE_KEY_CART } from "@/lib/config/constants";
import { defaultLogger as logger } from "@/lib/utils/logger";

const FILTER_DATES_STORAGE_KEY = "reservation_filter_dates";

/**
 * Saves the cart state to sessionStorage
 *
 * @param cart - The cart state to save
 */
export function saveCartToStorage(cart: CartState): void {
  try {
    sessionStorage.setItem(STORAGE_KEY_CART, JSON.stringify(cart));
  } catch (error) {
    logger.error("Failed to save cart to sessionStorage:", { error });
  }
}

/**
 * Loads the cart state from sessionStorage
 * Validates the data using Zod to ensure type safety
 *
 * @returns The cart state or null if not found or invalid
 */
export function loadCartFromStorage(): CartState | null {
  try {
    const data = sessionStorage.getItem(STORAGE_KEY_CART);
    if (!data) return null;

    const parsed = JSON.parse(data);
    const validated = cartStateSchema.safeParse(parsed);

    if (!validated.success) {
      logger.error("Invalid cart data in sessionStorage:", z.treeifyError(validated.error));
      return null;
    }

    return validated.data;
  } catch (error) {
    logger.error("Failed to load cart from sessionStorage:", { error });
    return null;
  }
}

/**
 * Clears the cart from sessionStorage
 */
export function clearCartFromStorage(): void {
  sessionStorage.removeItem(STORAGE_KEY_CART);
}

/**
 * Saves equipment filter dates to sessionStorage
 * Used to automatically populate reservation dates when navigating from equipment browse to checkout
 *
 * @param availableFrom - Start date filter (YYYY-MM-DD)
 * @param availableTo - End date filter (YYYY-MM-DD)
 */
export function saveFilterDatesToStorage(
  availableFrom: string | undefined,
  availableTo: string | undefined
): void {
  try {
    if (availableFrom && availableTo) {
      sessionStorage.setItem(
        FILTER_DATES_STORAGE_KEY,
        JSON.stringify({ availableFrom, availableTo })
      );
    } else {
      sessionStorage.removeItem(FILTER_DATES_STORAGE_KEY);
    }
  } catch (error) {
    logger.error("Failed to save filter dates to sessionStorage:", { error });
  }
}

/**
 * Loads equipment filter dates from sessionStorage
 *
 * @returns Filter dates or null if not found
 */
export function loadFilterDatesFromStorage(): {
  availableFrom: string;
  availableTo: string;
} | null {
  try {
    const data = sessionStorage.getItem(FILTER_DATES_STORAGE_KEY);
    if (!data) return null;

    const parsed = JSON.parse(data);
    if (parsed.availableFrom && parsed.availableTo) {
      return parsed;
    }
    return null;
  } catch (error) {
    logger.error("Failed to load filter dates from sessionStorage:", { error });
    return null;
  }
}
