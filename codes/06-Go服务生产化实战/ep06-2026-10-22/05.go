resp, err := client.Do(req)
if err != nil { return err }
if resp.StatusCode != 200 { return fmt.Errorf("status %d", resp.StatusCode) }
return nil   // resp.Body 没关，也没读
