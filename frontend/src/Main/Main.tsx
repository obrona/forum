import { AuthContext } from "@/Auth/Auth";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { DropdownMenu, DropdownMenuContent, DropdownMenuGroup, DropdownMenuItem, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarHeader, SidebarMenu, SidebarMenuButton, SidebarMenuItem, SidebarProvider, SidebarTrigger } from "@/components/ui/sidebar";
import { Plus, Snowflake, SquareLibrary, UserRoundPen } from "lucide-react";
import { useContext, useState } from "react";
import { Outlet, useLocation, useNavigate } from "react-router";
import { EditProfileDialog } from "./EditProfileDialog";


function AppSidebar() {
  const auth = useContext(AuthContext);
  const { username, email } = auth.user!;
  
  const { pathname } = useLocation();
  const [_, second] = pathname.split("/").filter(Boolean);

  const [editProfileDialogOpen, setEditProfileDialogOpen] = useState(false);

  const navigate = useNavigate();

  function isActive(name: string | undefined) {
    return second === name;
  }

  return (
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              size="lg"
              className="group-data-[collapsible=icon]:justify-center [&>svg]:size-6"
            >
              <Snowflake />
              <span className="group-data-[collapsible=icon]:hidden text-lg">Forum</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton 
                tooltip={'Topics'} 
                isActive={isActive(undefined)}
                onClick={() => navigate('/main')}
              >
                <SquareLibrary />
                <span>Topics</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>

        <SidebarGroup>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton 
                tooltip={'Add post'} 
                isActive={isActive('add-post')}
                onClick={() => navigate('/main/add-post')}
              >
                <Plus />
                <span>Add post</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>

        <SidebarGroup>
          <SidebarMenu>
            <SidebarMenuItem>
              <SidebarMenuButton 
                tooltip={'Add post'} 
                isActive={isActive('my-posts')}
                onClick={() => navigate('/main/my-posts')}
              >
                <UserRoundPen />
                <span>My posts</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>

      </SidebarContent>
      
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <DropdownMenu>
              <DropdownMenuTrigger
                render={
                  <SidebarMenuButton
                    size="lg"
                    className="data-popup-open:bg-sidebar-accent data-popup-open:text-sidebar-accent-foreground"
                  />
                }
              >
                <Avatar>
                  <AvatarImage alt={username} />
                  <AvatarFallback className="rounded-lg">
                    {username.slice(0, 2).toUpperCase()}
                  </AvatarFallback>
                </Avatar>
                <div className="grid flex-1 text-left text-sm leading-tight group-data-[collapsible=icon]:hidden">
                  <span className="truncate font-medium">{username}</span>
                  <span className="truncate text-xs">{email}</span>
                </div>
              </DropdownMenuTrigger>
              <DropdownMenuContent className='w-20' side='right'>
                <DropdownMenuGroup>
                  <DropdownMenuItem onClick={() => setEditProfileDialogOpen(true)}>Edit Profile</DropdownMenuItem>
                  <DropdownMenuItem variant="destructive" onClick={auth.logout}>
                    Logout
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
            <EditProfileDialog open={editProfileDialogOpen} setOpen={setEditProfileDialogOpen}/>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
    </Sidebar>
  )
}


export function Main() {
  return (
    <SidebarProvider>
      <AppSidebar />
      <main className='relative flex-1'>
        <SidebarTrigger className='absolute top-2 left-2' />
        <Outlet />
      </main>
    </SidebarProvider>
  )
}