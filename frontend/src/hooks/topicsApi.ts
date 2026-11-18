import { toast } from "sonner";
import { api, getErrorMessage } from "./api";

export interface Topic {
  id: number;
  content: string;
}

export async function getTopics(token: string): Promise<Topic[]> {
	try {
		const resp = await api.get<Topic[]>('/topics', {
			headers: {
				Authorization: `Bearer ${token}`
			}
		});
		return resp.data;
	} catch (err) {
		toast(getErrorMessage(err));
		return [];
	}
}