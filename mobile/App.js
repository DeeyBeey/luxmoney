import { StatusBar } from 'expo-status-bar';
import { useState } from 'react';
import { Button, StyleSheet, Text, View } from 'react-native';
import { createPlaidLinkSession } from 'react-native-plaid-link-sdk';

// adb reverse forwards the phone's localhost:8080 to the laptop's backend.
const backendUrl = 'http://localhost:8080';

export default function App() {
  const [status, setStatus] = useState('');

  async function connectBank() {
    setStatus('getting link token...');
    try {
      const response = await fetch(`${backendUrl}/api/link/token/create`, { method: 'POST' });
      // fetch only throws on network errors; a 502 from the backend still "succeeds".
      if (!response.ok) {
        setStatus(`backend error: ${response.status}`);
        return;
      }
      const { link_token: linkToken } = await response.json();

      setStatus('opening Plaid Link...');
      const linkSession = await createPlaidLinkSession({
        token: linkToken,
        // Runs later, after the user finishes Link, so the outer try/catch
        // can't see its errors: it needs its own.
        onSuccess: async (success) => {
          setStatus('saving bank...');
          try {
            const exchangeResponse = await fetch(`${backendUrl}/api/item/public-token/exchange`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ public_token: success.publicToken }),
            });
            if (!exchangeResponse.ok) {
              setStatus(`save failed: ${exchangeResponse.status}`);
              return;
            }
            setStatus('bank connected!');
          } catch (error) {
            setStatus(`save failed: ${error.message}`);
          }
        },
        onExit: (exit) => {
          setStatus(exit.error ? `Link error: ${exit.error.errorMessage}` : 'Link closed');
        },
        onEvent: () => {},
      });
      await linkSession.open();
    } catch (error) {
      setStatus(`backend unreachable: ${error.message}`);
    }
  }

  return (
    <View style={styles.container}>
      <Button title="Connect bank" onPress={connectBank} />
      <Text>{status}</Text>
      <StatusBar style="auto" />
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#fff',
    alignItems: 'center',
    justifyContent: 'center',
  },
});
