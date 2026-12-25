import { useState, type Dispatch, type SetStateAction } from 'react';
import { prepareServer, type HostFacts } from './sshApi';

type PrepareOptions = {
  onSuccess?: (facts: HostFacts) => void;
  onError?: (message: string) => void;
};

export function usePrepareServer(
  setHostFactsById: Dispatch<SetStateAction<Record<string, HostFacts>>>,
  options: PrepareOptions = {},
) {
  const [preparingIDs, setPreparingIDs] = useState<string[]>([]);
  const [prepareErrorsById, setPrepareErrorsById] = useState<Record<string, string>>({});

  async function runPrepare(profileID: string) {
    setPreparingIDs((current) => (current.includes(profileID) ? current : [...current, profileID]));
    setPrepareErrorsById((current) => ({ ...current, [profileID]: '' }));
    try {
      const facts = await prepareServer(profileID);
      setHostFactsById((current) => ({ ...current, [profileID]: facts }));
      options.onSuccess?.(facts);
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Vorbereitung fehlgeschlagen.';
      setPrepareErrorsById((current) => ({ ...current, [profileID]: message }));
      options.onError?.(message);
    } finally {
      setPreparingIDs((current) => current.filter((id) => id !== profileID));
    }
  }

  return { preparingIDs, prepareErrorsById, runPrepare };
}