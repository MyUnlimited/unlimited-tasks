import {useMutation} from '@tanstack/vue-query'
import {taskReservationCreate, taskReservationDelete} from '@/client/generated'
import {i18n} from '@/i18n'
import {contextMutationOptions} from './contextMutation'
import {invalidateTaskMembership} from './taskCache'
import {taskKeys} from './tasks'

export function useSetTaskReservationMutation() {
	return useMutation(contextMutationOptions({
		mutationFn: async ({taskId, reserved}: {taskId: number, reserved: boolean}) => {
			await (reserved ? taskReservationCreate : taskReservationDelete)({path: {task: taskId}, throwOnError: true})
		},
		// Related tasks are reserved along with it, so every loaded detail may have changed.
		onSettled: async ({taskId}, client) => {
			await invalidateTaskMembership(client, taskId)
			await client.invalidateQueries({queryKey: taskKeys.details})
		},
		successMessage: (_data, {reserved}) => i18n.global.t(reserved ? 'reservation.reserveSuccess' : 'reservation.releaseSuccess'),
	}))
}
