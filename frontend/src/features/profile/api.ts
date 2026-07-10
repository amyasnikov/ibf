import type { components } from '../../api/schema';
import { patchJson } from '../../api/client';
import type { UserUpdate } from '../../api/types';

type MessageResponse = components['schemas']['api_rest.MessageResponse'];

export function updateProfile(
  id: number,
  body: UserUpdate,
): Promise<MessageResponse> {
  return patchJson<MessageResponse>(`/users/${id}`, body);
}
