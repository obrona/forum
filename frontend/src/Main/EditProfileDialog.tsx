import { AuthContext } from "@/Auth/Auth";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger, DialogDescription, DialogFooter, DialogClose } from "@/components/ui/dialog";
import { FieldGroup, Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Spinner } from "@/components/ui/spinner";
import { useContext, useState } from "react";
import { toast } from "sonner";

interface Props {
  open: boolean;
  setOpen(open: boolean): void;
}

export function EditProfileDialog({ open, setOpen }: Props) {
  const auth = useContext(AuthContext)
  const [loading, setLoading] = useState(false);
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');

  async function submit() {
    if (!username && !email && !password) {
      toast.error('All fields are empty. No update needed.');
      return;
    }

    setLoading(true);
    await new Promise((res) => setTimeout(res, 1000));
    auth.update(username || null, email || null, password || null);
    setLoading(false);
    setOpen(false);
  }


  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogContent showCloseButton={false}>
        <DialogHeader>
          <DialogTitle>Edit profile</DialogTitle>
          <DialogDescription>Make changes to your profile here. Click save when you're done.</DialogDescription>
        </DialogHeader>

        <FieldGroup>
          <Field>
            <Label>Username</Label>
            <Input type='text' onChange={e => setUsername(e.target.value)} />
          </Field>
          <Field>
            <Label>Email</Label>
            <Input type='email' onChange={e => setEmail(e.target.value)} />
          </Field>
          <Field>
            <Label>Password</Label>
            <Input type='password' onChange={e => setPassword(e.target.value)} />
          </Field>
        </FieldGroup>
        <DialogFooter>
          <DialogClose render={<Button variant='outline'>Cancel</Button>} />
          <Button onClick={submit} disabled={loading}>
            {loading && <Spinner />}
            Save changes
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}